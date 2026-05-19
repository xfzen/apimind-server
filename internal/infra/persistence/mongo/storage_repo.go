package mongo

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"apimind/internal/domain"
)

// StorageRepository manages persistence for arbitrary storage blobs.
type StorageRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

// NewStorageRepository constructs the repository and ensures indexes.
func NewStorageRepository(db *mongo.Database, seq *SequenceStore) (*StorageRepository, error) {
	coll := db.Collection("storage")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	models := []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "key", Value: 1}},
			Options: options.Index().SetUnique(true).SetPartialFilterExpression(bson.M{"deleted_at": bson.M{"$exists": false}}),
		},
	}
	if err := ensureIndexes(ctx, coll, models); err != nil {
		return nil, err
	}
	return &StorageRepository{coll: coll, seq: seq}, nil
}

// Save persists storage data for the provided key. If insert is true a new record will be created.
func (r *StorageRepository) Save(ctx context.Context, key int64, payload interface{}, insert bool) error {
	serialized, err := marshalStorage(payload)
	if err != nil {
		return err
	}
	document := bson.M{"key": key, "data": serialized}
	if insert {
		storage := domain.Storage{Key: key, Data: serialized}
		if storage.ID == 0 {
			next, err := r.seq.Next(ctx, r.coll.Name())
			if err != nil {
				return err
			}
			storage.ID = next
		}
		_, err = r.coll.InsertOne(ctx, storage)
		return err
	}

	update := bson.D{{Key: "$set", Value: document}, {Key: "$unset", Value: bson.M{"deleted_at": ""}}}
	res, err := r.coll.UpdateOne(ctx, bson.M{"key": key}, update)
	if err != nil {
		return err
	}
	if res.MatchedCount > 0 {
		return nil
	}

	storage := domain.Storage{Key: key, Data: serialized}
	if storage.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		storage.ID = next
	}
	_, err = r.coll.InsertOne(ctx, storage)
	return err
}

// Delete performs a soft delete on the storage entry.
func (r *StorageRepository) Delete(ctx context.Context, key int64) error {
	update := bson.M{"$set": bson.M{"deleted_at": nowPtr()}}
	_, err := r.coll.UpdateOne(ctx, withNotDeleted(bson.M{"key": key}), update)
	return err
}

// Get retrieves storage payload and unmarshals it into the provided destination.
func (r *StorageRepository) Get(ctx context.Context, key int64, dst interface{}) error {
	filter := withNotDeleted(bson.M{"key": key})
	var storage domain.Storage
	err := r.coll.FindOne(ctx, filter).Decode(&storage)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil
		}
		return err
	}
	if dst == nil {
		return nil
	}
	if storage.Data == "" {
		return nil
	}
	return json.Unmarshal([]byte(storage.Data), dst)
}

// GetRaw returns the underlying storage document.
func (r *StorageRepository) GetRaw(ctx context.Context, key int64) (*domain.Storage, error) {
	filter := withNotDeleted(bson.M{"key": key})
	var storage domain.Storage
	err := r.coll.FindOne(ctx, filter).Decode(&storage)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &storage, nil
}

func marshalStorage(payload interface{}) (string, error) {
	if payload == nil {
		return "{}", nil
	}
	bytes, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
