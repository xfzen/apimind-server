package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"apimind/internal/domain"
)

// InterfaceCaseRepository manages persistence for interface cases.
type InterfaceCaseRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

// NewInterfaceCaseRepository constructs a repository for interface cases.
func NewInterfaceCaseRepository(db *mongo.Database, seq *SequenceStore) (*InterfaceCaseRepository, error) {
	coll := db.Collection("interface_case")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "uid", Value: 1}}},
		{Keys: bson.D{{Key: "col_id", Value: 1}}},
		{Keys: bson.D{{Key: "project_id", Value: 1}}},
	}
	if err := ensureIndexes(ctx, coll, indexes); err != nil {
		return nil, err
	}
	return &InterfaceCaseRepository{coll: coll, seq: seq}, nil
}

// Create inserts a new interface case.
func (r *InterfaceCaseRepository) Create(ctx context.Context, c *domain.InterfaceCase) error {
	if c.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		c.ID = next
	}
	_, err := r.coll.InsertOne(ctx, c)
	return err
}

// CountAll returns the total number of cases.
func (r *InterfaceCaseRepository) CountAll(ctx context.Context) (int64, error) {
	return r.coll.CountDocuments(ctx, withNotDeleted(nil))
}

// Get retrieves a case by identifier.
func (r *InterfaceCaseRepository) Get(ctx context.Context, id int64) (*domain.InterfaceCase, error) {
	filter := withNotDeleted(bson.M{"_id": id})
	var c domain.InterfaceCase
	err := r.coll.FindOne(ctx, filter).Decode(&c)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

// ListByCollection returns cases belonging to a collection.
func (r *InterfaceCaseRepository) ListByCollection(ctx context.Context, collectionID int64, projection bson.M) ([]domain.InterfaceCase, error) {
	filter := withNotDeleted(bson.M{"col_id": collectionID})
	opts := options.Find()
	if len(projection) > 0 {
		opts.SetProjection(projection)
	}
	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var list []domain.InterfaceCase
	if err := cursor.All(ctx, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// SoftDelete marks a case as deleted.
func (r *InterfaceCaseRepository) SoftDelete(ctx context.Context, id int64) error {
	update := bson.M{"$set": bson.M{"deleted_at": nowPtr()}}
	_, err := r.coll.UpdateOne(ctx, withNotDeleted(bson.M{"_id": id}), update)
	return err
}

// SoftDeleteByProject marks cases by project as deleted.
func (r *InterfaceCaseRepository) SoftDeleteByProject(ctx context.Context, projectID int64) error {
	update := bson.M{"$set": bson.M{"deleted_at": nowPtr()}}
	_, err := r.coll.UpdateMany(ctx, withNotDeleted(bson.M{"project_id": projectID}), update)
	return err
}

// SoftDeleteByInterface marks cases linked to an interface as deleted.
func (r *InterfaceCaseRepository) SoftDeleteByInterface(ctx context.Context, interfaceID int64) error {
	update := bson.M{"$set": bson.M{"deleted_at": nowPtr()}}
	_, err := r.coll.UpdateMany(ctx, withNotDeleted(bson.M{"interface_id": interfaceID}), update)
	return err
}

// SoftDeleteByCollection marks cases belonging to a collection as deleted.
func (r *InterfaceCaseRepository) SoftDeleteByCollection(ctx context.Context, collectionID int64) error {
	update := bson.M{"$set": bson.M{"deleted_at": nowPtr()}}
	_, err := r.coll.UpdateMany(ctx, withNotDeleted(bson.M{"col_id": collectionID}), update)
	return err
}

// Update modifies case fields and refreshes update time.
func (r *InterfaceCaseRepository) Update(ctx context.Context, id int64, updates bson.M) error {
	if len(updates) == 0 {
		return nil
	}
	updates["up_time"] = time.Now().Unix()
	update := bson.M{"$set": updates}
	_, err := r.coll.UpdateOne(ctx, withNotDeleted(bson.M{"_id": id}), update)
	return err
}

// UpdateIndex changes the ordering index of a case.
func (r *InterfaceCaseRepository) UpdateIndex(ctx context.Context, id, index int64) error {
	update := bson.M{"$set": bson.M{"index": index}}
	_, err := r.coll.UpdateOne(ctx, withNotDeleted(bson.M{"_id": id}), update)
	return err
}
