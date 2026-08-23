package mongo

import (
	"context"
	"time"

	ecpintegration "apimind/internal/ecp"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ECPProjectionRepository struct{ coll *mongo.Collection }

func NewECPProjectionRepository(db *mongo.Database) (*ECPProjectionRepository, error) {
	coll := db.Collection("ecp_projection_operations")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := coll.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "operation_id", Value: 1}}, Options: options.Index().SetUnique(true)})
	if err != nil {
		return nil, err
	}
	return &ECPProjectionRepository{coll: coll}, nil
}

func (r *ECPProjectionRepository) Apply(ctx context.Context, value ecpintegration.CompatibilityProjection) (bool, error) {
	document := bson.M{
		"operation_id": value.OperationID, "resource_type": value.ResourceType, "resource_id": value.ResourceID,
		"payload_hash": value.PayloadHash, "payload": value.Payload, "applied_at": time.Now().UTC(),
	}
	_, err := r.coll.InsertOne(ctx, document)
	if err == nil {
		return true, nil
	}
	if !mongo.IsDuplicateKeyError(err) {
		return false, err
	}
	var existing struct {
		PayloadHash string `bson:"payload_hash"`
	}
	if findErr := r.coll.FindOne(ctx, bson.M{"operation_id": value.OperationID}).Decode(&existing); findErr != nil {
		return false, findErr
	}
	if existing.PayloadHash != value.PayloadHash {
		return false, ecpintegration.ErrProjectionConflict
	}
	return false, nil
}
