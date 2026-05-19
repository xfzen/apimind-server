package mongo

import (
	"context"
	"errors"
	"math/rand"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	defaultSequenceField = "_id"
	defaultSequenceStart = 11
)

// SequenceStore manages numeric identity counters per collection.
type SequenceStore struct {
	coll       *mongo.Collection
	increments sync.Map
}

func init() {
	rand.Seed(time.Now().UnixNano())
}

// NewSequenceStore constructs a sequence store backed by the given database.
func NewSequenceStore(db *mongo.Database) (*SequenceStore, error) {
	coll := db.Collection("identitycounters")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	index := mongo.IndexModel{
		Keys:    bson.D{{Key: "field", Value: 1}, {Key: "model", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	if _, err := coll.Indexes().CreateOne(ctx, index); err != nil && !errors.Is(err, mongo.ErrNilDocument) {
		return nil, err
	}

	return &SequenceStore{coll: coll}, nil
}

// Next returns the next incremental identifier for the provided model name.
func (s *SequenceStore) Next(ctx context.Context, model string) (int64, error) {
	inc := s.incrementFor(model)
	filter := bson.M{"model": model, "field": defaultSequenceField}
	update := bson.D{
		{Key: "$setOnInsert", Value: bson.M{"count": defaultSequenceStart - inc}},
		{Key: "$inc", Value: bson.M{"count": inc}},
	}

	opts := options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)
	var doc struct {
		Count int64 `bson:"count"`
	}

	if err := s.coll.FindOneAndUpdate(ctx, filter, update, opts).Decode(&doc); err != nil {
		return 0, err
	}

	return doc.Count, nil
}

func (s *SequenceStore) incrementFor(model string) int64 {
	if val, ok := s.increments.Load(model); ok {
		if inc, ok := val.(int64); ok {
			return inc
		}
	}
	inc := int64(rand.Intn(10) + 1)
	s.increments.Store(model, inc)
	return inc
}

// withNotDeleted merges the provided filter with a soft-delete guard.
func withNotDeleted(filter bson.M) bson.M {
	merged := bson.M{"deleted_at": bson.M{"$exists": false}}
	if filter == nil {
		return merged
	}
	for k, v := range filter {
		merged[k] = v
	}
	return merged
}

// ensureIndexes applies all provided index models to the collection.
func ensureIndexes(ctx context.Context, coll *mongo.Collection, models []mongo.IndexModel) error {
	if len(models) == 0 {
		return nil
	}
	_, err := coll.Indexes().CreateMany(ctx, models)
	if err != nil && !errors.Is(err, mongo.ErrNilDocument) {
		return err
	}
	return nil
}

// nowPtr returns a pointer to the current UTC time; useful for soft deletes.
func nowPtr() *time.Time {
	t := time.Now().UTC()
	return &t
}
