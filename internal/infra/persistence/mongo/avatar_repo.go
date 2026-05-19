package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"apimind/internal/domain"
)

// AvatarRepository manages avatar persistence operations.
type AvatarRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

// NewAvatarRepository constructs an AvatarRepository and ensures indexes.
func NewAvatarRepository(db *mongo.Database, seq *SequenceStore) (*AvatarRepository, error) {
	coll := db.Collection("avatar")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "uid", Value: 1}},
		},
	}
	if err := ensureIndexes(ctx, coll, indexes); err != nil {
		return nil, err
	}
	return &AvatarRepository{coll: coll, seq: seq}, nil
}

// Get fetches avatar data for a user.
func (r *AvatarRepository) Get(ctx context.Context, uid int64) (*domain.Avatar, error) {
	filter := bson.M{"uid": uid}
	var avatar domain.Avatar
	err := r.coll.FindOne(ctx, filter).Decode(&avatar)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &avatar, nil
}

// Upsert stores or updates avatar information for the given user.
func (r *AvatarRepository) Upsert(ctx context.Context, uid int64, basecode, avatarType string) error {
	activeFilter := bson.M{"uid": uid}
	update := bson.M{"$set": bson.M{"basecode": basecode, "type": avatarType}}

	res, err := r.coll.UpdateOne(ctx, activeFilter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount > 0 {
		return nil
	}

	nextID, err := r.seq.Next(ctx, r.coll.Name())
	if err != nil {
		return err
	}

	upsertUpdate := bson.D{
		{Key: "$set", Value: bson.M{"basecode": basecode, "type": avatarType}},
		{Key: "$setOnInsert", Value: bson.M{"_id": nextID, "uid": uid}},
	}
	opts := options.Update().SetUpsert(true)
	_, err = r.coll.UpdateOne(ctx, bson.M{"uid": uid}, upsertUpdate, opts)
	return err
}

// SoftDelete removes avatar data.
func (r *AvatarRepository) SoftDelete(ctx context.Context, uid int64) error {
	_, err := r.coll.DeleteOne(ctx, bson.M{"uid": uid})
	return err
}
