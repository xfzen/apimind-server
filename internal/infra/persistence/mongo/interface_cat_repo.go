package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"apimind/internal/domain"
)

// InterfaceCategoryRepository handles persistence for interface categories.
type InterfaceCategoryRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

// NewInterfaceCategoryRepository constructs the repository and ensures indexes.
func NewInterfaceCategoryRepository(db *mongo.Database, seq *SequenceStore) (*InterfaceCategoryRepository, error) {
	coll := db.Collection("interface_cat")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "uid", Value: 1}}},
		{Keys: bson.D{{Key: "project_id", Value: 1}}},
	}
	if err := ensureIndexes(ctx, coll, indexes); err != nil {
		return nil, err
	}
	return &InterfaceCategoryRepository{coll: coll, seq: seq}, nil
}

// Create inserts a new category.
func (r *InterfaceCategoryRepository) Create(ctx context.Context, cat *domain.InterfaceCategory) error {
	if cat.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		cat.ID = next
	}
	_, err := r.coll.InsertOne(ctx, cat)
	return err
}

// Get retrieves a category by id.
func (r *InterfaceCategoryRepository) Get(ctx context.Context, id int64) (*domain.InterfaceCategory, error) {
	filter := withNotDeleted(bson.M{"_id": id})
	var cat domain.InterfaceCategory
	err := r.coll.FindOne(ctx, filter).Decode(&cat)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &cat, nil
}

// CountByName returns the number of categories with the same name.
func (r *InterfaceCategoryRepository) CountByName(ctx context.Context, name string) (int64, error) {
	return r.coll.CountDocuments(ctx, withNotDeleted(bson.M{"name": name}))
}

// ListByProject returns ordered categories for a project.
func (r *InterfaceCategoryRepository) ListByProject(ctx context.Context, projectID int64) ([]domain.InterfaceCategory, error) {
	filter := withNotDeleted(bson.M{"project_id": projectID})
	opts := options.Find().SetSort(bson.D{{Key: "index", Value: 1}})
	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var cats []domain.InterfaceCategory
	if err := cursor.All(ctx, &cats); err != nil {
		return nil, err
	}
	return cats, nil
}

// SoftDelete marks a category as deleted.
func (r *InterfaceCategoryRepository) SoftDelete(ctx context.Context, id int64) error {
	update := bson.M{"$set": bson.M{"deleted_at": nowPtr()}}
	_, err := r.coll.UpdateOne(ctx, withNotDeleted(bson.M{"_id": id}), update)
	return err
}

// SoftDeleteByProject marks categories of a project as deleted.
func (r *InterfaceCategoryRepository) SoftDeleteByProject(ctx context.Context, projectID int64) error {
	update := bson.M{"$set": bson.M{"deleted_at": nowPtr()}}
	_, err := r.coll.UpdateMany(ctx, withNotDeleted(bson.M{"project_id": projectID}), update)
	return err
}

// Update modifies category fields and sets update time.
func (r *InterfaceCategoryRepository) Update(ctx context.Context, id int64, updates bson.M) error {
	if len(updates) == 0 {
		return nil
	}
	updates["up_time"] = time.Now().Unix()
	update := bson.M{"$set": updates}
	_, err := r.coll.UpdateOne(ctx, withNotDeleted(bson.M{"_id": id}), update)
	return err
}

// UpdateIndex sets the ordering index for a category.
func (r *InterfaceCategoryRepository) UpdateIndex(ctx context.Context, id, index int64) error {
	update := bson.M{"$set": bson.M{"index": index}}
	_, err := r.coll.UpdateOne(ctx, withNotDeleted(bson.M{"_id": id}), update)
	return err
}
