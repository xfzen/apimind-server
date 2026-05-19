package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"apimind/internal/domain"
)

// FollowRepository manages persistence for user follow documents.
type FollowRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

// NewFollowRepository constructs a FollowRepository ensuring indexes.
func NewFollowRepository(db *mongo.Database, seq *SequenceStore) (*FollowRepository, error) {
	coll := db.Collection("follow")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "uid", Value: 1}}},
		{Keys: bson.D{{Key: "projectid", Value: 1}}},
	}
	if err := ensureIndexes(ctx, coll, indexes); err != nil {
		return nil, err
	}
	return &FollowRepository{coll: coll, seq: seq}, nil
}

// Create stores a new follow relationship.
func (r *FollowRepository) Create(ctx context.Context, follow *domain.Follow) error {
	if follow.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		follow.ID = next
	}
	_, err := r.coll.InsertOne(ctx, follow)
	return err
}

// Delete removes a follow record logically.
func (r *FollowRepository) Delete(ctx context.Context, projectID, uid int64) error {
	update := bson.M{"$set": bson.M{"deleted_at": nowPtr()}}
	_, err := r.coll.UpdateMany(ctx, withNotDeleted(bson.M{"projectid": projectID, "uid": uid}), update)
	return err
}

// DeleteByProjectID removes all follows for a project logically.
func (r *FollowRepository) DeleteByProjectID(ctx context.Context, projectID int64) error {
	update := bson.M{"$set": bson.M{"deleted_at": nowPtr()}}
	_, err := r.coll.UpdateMany(ctx, withNotDeleted(bson.M{"projectid": projectID}), update)
	return err
}

// List returns follows for a user.
func (r *FollowRepository) List(ctx context.Context, uid int64) ([]domain.Follow, error) {
	cursor, err := r.coll.Find(ctx, withNotDeleted(bson.M{"uid": uid}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var data []domain.Follow
	if err := cursor.All(ctx, &data); err != nil {
		return nil, err
	}
	return data, nil
}

// ListByProjectID returns follows tied to a project.
func (r *FollowRepository) ListByProjectID(ctx context.Context, projectID int64) ([]domain.Follow, error) {
	cursor, err := r.coll.Find(ctx, withNotDeleted(bson.M{"projectid": projectID}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var data []domain.Follow
	if err := cursor.All(ctx, &data); err != nil {
		return nil, err
	}
	return data, nil
}

// CountByProject ensures deduplication of follow relationships.
func (r *FollowRepository) CountByProject(ctx context.Context, uid, projectID int64) (int64, error) {
	filter := withNotDeleted(bson.M{"uid": uid, "projectid": projectID})
	return r.coll.CountDocuments(ctx, filter)
}

// UpdateByProject updates follow metadata keyed by uid and project id.
func (r *FollowRepository) UpdateByProject(ctx context.Context, uid, projectID int64, updates bson.M) error {
	if len(updates) == 0 {
		return nil
	}
	update := bson.M{"$set": updates}
	_, err := r.coll.UpdateOne(ctx, withNotDeleted(bson.M{"uid": uid, "projectid": projectID}), update)
	return err
}
