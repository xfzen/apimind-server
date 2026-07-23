package mongo

import (
	"context"
	"time"

	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// DocRepository manages workspace and project Markdown documents.
type DocRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

func NewDocRepository(db *mongo.Database, seq *SequenceStore) (*DocRepository, error) {
	coll := db.Collection("doc")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := ensureIndexes(ctx, coll, []mongo.IndexModel{
		{Keys: bson.D{{Key: "workspace_id", Value: 1}, {Key: "project_id", Value: 1}, {Key: "parent_id", Value: 1}, {Key: "sort", Value: 1}}},
		{Keys: bson.D{{Key: "workspace_id", Value: 1}, {Key: "project_id", Value: 1}, {Key: "slug", Value: 1}}},
		{Keys: bson.D{{Key: "workspace_id", Value: 1}, {Key: "project_id", Value: 1}, {Key: "deleted_at", Value: 1}}},
	}); err != nil {
		return nil, err
	}
	return &DocRepository{coll: coll, seq: seq}, nil
}

func (r *DocRepository) ListByScope(ctx context.Context, workspaceID, projectID int64) ([]domain.Doc, error) {
	cur, err := r.coll.Find(ctx, bson.M{
		"workspace_id": workspaceID,
		"project_id":   projectID,
		"deleted_at":   bson.M{"$exists": false},
	})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var items []domain.Doc
	if err := cur.All(ctx, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *DocRepository) Get(ctx context.Context, id int64) (*domain.Doc, error) {
	var item domain.Doc
	err := r.coll.FindOne(ctx, bson.M{"_id": id, "deleted_at": bson.M{"$exists": false}}).Decode(&item)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *DocRepository) FirstByScope(ctx context.Context, workspaceID, projectID int64) (*domain.Doc, error) {
	var item domain.Doc
	err := r.coll.FindOne(ctx, bson.M{
		"workspace_id": workspaceID,
		"project_id":   projectID,
		"deleted_at":   bson.M{"$exists": false},
	}).Decode(&item)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *DocRepository) Create(ctx context.Context, item *domain.Doc) error {
	if item.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		item.ID = next
	}
	_, err := r.coll.InsertOne(ctx, item)
	return err
}

func (r *DocRepository) Update(ctx context.Context, id int64, updates bson.M) error {
	if len(updates) == 0 {
		return nil
	}
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": id, "deleted_at": bson.M{"$exists": false}}, bson.M{"$set": updates})
	return err
}

func (r *DocRepository) SoftDelete(ctx context.Context, id, deletedAt int64) error {
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": id, "deleted_at": bson.M{"$exists": false}}, bson.M{"$set": bson.M{"deleted_at": deletedAt}})
	return err
}
