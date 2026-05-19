package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"apimind/internal/domain"
)

// InterfaceCollectionRepository manages persistence for interface collections.
type InterfaceCollectionRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

// NewInterfaceCollectionRepository constructs the repository and ensures indexes.
func NewInterfaceCollectionRepository(db *mongo.Database, seq *SequenceStore) (*InterfaceCollectionRepository, error) {
	coll := db.Collection("interface_col")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "uid", Value: 1}}},
		{Keys: bson.D{{Key: "project_id", Value: 1}}},
	}
	if err := ensureIndexes(ctx, coll, indexes); err != nil {
		return nil, err
	}
	return &InterfaceCollectionRepository{coll: coll, seq: seq}, nil
}

// Create inserts a new interface collection.
func (r *InterfaceCollectionRepository) Create(ctx context.Context, col *domain.InterfaceCollection) error {
	if col.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		col.ID = next
	}
	_, err := r.coll.InsertOne(ctx, col)
	return err
}

// Get retrieves a collection by id.
func (r *InterfaceCollectionRepository) Get(ctx context.Context, id int64) (*domain.InterfaceCollection, error) {
	filter := withNotDeleted(bson.M{"_id": id})
	var col domain.InterfaceCollection
	err := r.coll.FindOne(ctx, filter).Decode(&col)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &col, nil
}

// CountByName checks for duplicate collection names.
func (r *InterfaceCollectionRepository) CountByName(ctx context.Context, name string) (int64, error) {
	return r.coll.CountDocuments(ctx, withNotDeleted(bson.M{"name": name}))
}

// ListByProject returns collections for a project.
func (r *InterfaceCollectionRepository) ListByProject(ctx context.Context, projectID int64, projection bson.M) ([]domain.InterfaceCollection, error) {
	filter := withNotDeleted(bson.M{"project_id": projectID})
	opts := options.Find()
	if len(projection) > 0 {
		opts.SetProjection(projection)
	}
	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var cols []domain.InterfaceCollection
	if err := cursor.All(ctx, &cols); err != nil {
		return nil, err
	}
	return cols, nil
}

// SoftDelete marks a collection as deleted.
func (r *InterfaceCollectionRepository) SoftDelete(ctx context.Context, id int64) error {
	update := bson.M{"$set": bson.M{"deleted_at": nowPtr()}}
	_, err := r.coll.UpdateOne(ctx, withNotDeleted(bson.M{"_id": id}), update)
	return err
}

// SoftDeleteByProject removes collections for a project logically.
func (r *InterfaceCollectionRepository) SoftDeleteByProject(ctx context.Context, projectID int64) error {
	update := bson.M{"$set": bson.M{"deleted_at": nowPtr()}}
	_, err := r.coll.UpdateMany(ctx, withNotDeleted(bson.M{"project_id": projectID}), update)
	return err
}

// Update modifies collection metadata.
func (r *InterfaceCollectionRepository) Update(ctx context.Context, id int64, updates bson.M) error {
	if len(updates) == 0 {
		return nil
	}
	updates["up_time"] = time.Now().Unix()
	update := bson.M{"$set": updates}
	_, err := r.coll.UpdateOne(ctx, withNotDeleted(bson.M{"_id": id}), update)
	return err
}

// UpdateIndex sets the ordering index for a collection.
func (r *InterfaceCollectionRepository) UpdateIndex(ctx context.Context, id, index int64) error {
	update := bson.M{"$set": bson.M{"index": index}}
	_, err := r.coll.UpdateOne(ctx, withNotDeleted(bson.M{"_id": id}), update)
	return err
}
