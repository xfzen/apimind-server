package mongo

import (
	"context"
	"strconv"
	"time"

	"apimind/internal/domain"
	ecpintegration "apimind/internal/ecp"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ECPProjectionRepository struct {
	coll     *mongo.Collection
	groups   *mongo.Collection
	projects *mongo.Collection
}

func NewECPProjectionRepository(db *mongo.Database) (*ECPProjectionRepository, error) {
	coll := db.Collection("ecp_projection_operations")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := coll.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "operation_id", Value: 1}}, Options: options.Index().SetUnique(true)})
	if err != nil {
		return nil, err
	}
	return &ECPProjectionRepository{coll: coll, groups: db.Collection("group"), projects: db.Collection("project")}, nil
}

func (r *ECPProjectionRepository) Apply(ctx context.Context, value ecpintegration.CompatibilityProjection) (bool, error) {
	now := time.Now().UTC()
	document := bson.M{
		"operation_id": value.OperationID, "resource_type": value.ResourceType, "resource_id": value.ResourceID,
		"payload_hash": value.PayloadHash, "payload": value.Payload, "status": "pending", "created_at": now,
	}
	_, err := r.coll.InsertOne(ctx, document)
	if err != nil && !mongo.IsDuplicateKeyError(err) {
		return false, err
	}
	if mongo.IsDuplicateKeyError(err) {
		var existing struct {
			ResourceType string `bson:"resource_type"`
			ResourceID   string `bson:"resource_id"`
			PayloadHash  string `bson:"payload_hash"`
			Status       string `bson:"status"`
		}
		if findErr := r.coll.FindOne(ctx, bson.M{"operation_id": value.OperationID}).Decode(&existing); findErr != nil {
			return false, findErr
		}
		if existing.ResourceType != value.ResourceType || existing.ResourceID != value.ResourceID || existing.PayloadHash != value.PayloadHash {
			return false, ecpintegration.ErrProjectionConflict
		}
		if existing.Status == "applied" {
			return false, nil
		}
	}

	resourceID, parseErr := strconv.ParseInt(value.ResourceID, 10, 64)
	if parseErr != nil || resourceID <= 0 {
		return false, ecpintegration.ErrResourceNotFound
	}
	var result *mongo.UpdateResult
	switch value.ResourceType {
	case "workspace":
		members := make([]domain.GroupMember, len(value.Members))
		for index, member := range value.Members {
			members[index] = domain.GroupMember{UID: member.UID, Role: member.Role, Username: member.Username, Email: member.Email}
		}
		result, err = r.groups.UpdateOne(ctx, bson.M{"_id": resourceID}, bson.M{"$set": bson.M{"members": members, "up_time": now.Unix()}})
	case "project":
		members := make([]domain.ProjectMember, len(value.Members))
		for index, member := range value.Members {
			members[index] = domain.ProjectMember{UID: member.UID, Role: member.Role, Username: member.Username, Email: member.Email, EmailNotice: false}
		}
		result, err = r.projects.UpdateOne(ctx, bson.M{"_id": resourceID}, bson.M{"$set": bson.M{"members": members, "up_time": now.Unix()}})
	default:
		return false, ecpintegration.ErrResourceNotFound
	}
	if err != nil {
		return false, err
	}
	if result.MatchedCount == 0 {
		return false, ecpintegration.ErrResourceNotFound
	}
	markResult, err := r.coll.UpdateOne(ctx, bson.M{
		"operation_id": value.OperationID,
		"payload_hash": value.PayloadHash,
		"status":       bson.M{"$ne": "applied"},
	}, bson.M{"$set": bson.M{"status": "applied", "applied_at": time.Now().UTC()}})
	if err != nil {
		return false, err
	}
	return markResult.ModifiedCount == 1, nil
}
