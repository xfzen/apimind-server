package mongocompat

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	defaultSequenceField = "_id"
	defaultSequenceStart = int64(11)
)

type SequenceStore struct {
	db   *mongo.Database
	coll *mongo.Collection
	step int64
}

func NewSequenceStore(ctx context.Context, db *mongo.Database, step int64) (*SequenceStore, error) {
	if step <= 0 {
		step = 1
	}
	coll := db.Collection("identitycounters")
	index := mongo.IndexModel{
		Keys:    bson.D{{Key: "field", Value: 1}, {Key: "model", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	indexCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if _, err := coll.Indexes().CreateOne(indexCtx, index); err != nil && !errors.Is(err, mongo.ErrNilDocument) {
		return nil, err
	}
	return &SequenceStore{db: db, coll: coll, step: step}, nil
}

func (s *SequenceStore) Next(ctx context.Context, model string) (int64, error) {
	filter := bson.M{"model": model, "field": defaultSequenceField}
	if err := s.ensureCounter(ctx, model, filter); err != nil {
		return 0, err
	}

	update := bson.M{"$inc": bson.M{"count": s.step}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var doc struct {
		Count int64 `bson:"count"`
	}
	if err := s.coll.FindOneAndUpdate(ctx, filter, update, opts).Decode(&doc); err != nil {
		return 0, err
	}
	return doc.Count, nil
}

func (s *SequenceStore) Promote(ctx context.Context, model string, id int64) error {
	filter := bson.M{"model": model, "field": defaultSequenceField}
	if err := s.ensureCounter(ctx, model, filter); err != nil {
		return err
	}
	_, err := s.coll.UpdateOne(ctx, filter, bson.M{"$max": bson.M{"count": id}})
	return err
}

func (s *SequenceStore) ensureCounter(ctx context.Context, model string, filter bson.M) error {
	_, err := s.coll.UpdateOne(
		ctx,
		filter,
		bson.M{"$setOnInsert": bson.M{"model": model, "field": defaultSequenceField, "count": defaultSequenceStart - s.step}},
		options.Update().SetUpsert(true),
	)
	if err != nil {
		return err
	}
	maxID, err := s.maxCollectionID(ctx, model)
	if err != nil {
		return err
	}
	if maxID <= 0 {
		return nil
	}
	_, err = s.coll.UpdateOne(ctx, filter, bson.M{"$max": bson.M{"count": maxID}})
	return err
}

func (s *SequenceStore) maxCollectionID(ctx context.Context, model string) (int64, error) {
	var doc struct {
		ID int64 `bson:"_id"`
	}
	err := s.db.Collection(model).FindOne(ctx, bson.M{}, options.FindOne().SetSort(bson.D{{Key: "_id", Value: -1}})).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return 0, nil
		}
		return 0, err
	}
	return doc.ID, nil
}
