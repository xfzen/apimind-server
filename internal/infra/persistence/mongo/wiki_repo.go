package mongo

import (
	"context"
	"time"

	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// WikiRepository manages the legacy yapi-plugin-wiki collection.
type WikiRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

func NewWikiRepository(db *mongo.Database, seq *SequenceStore) (*WikiRepository, error) {
	coll := db.Collection("wiki")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := ensureIndexes(ctx, coll, []mongo.IndexModel{
		{Keys: bson.D{{Key: "project_id", Value: 1}}},
	}); err != nil {
		return nil, err
	}
	return &WikiRepository{coll: coll, seq: seq}, nil
}

func (r *WikiRepository) Get(ctx context.Context, projectID int64) (*domain.Wiki, error) {
	var wiki domain.Wiki
	err := r.coll.FindOne(ctx, bson.M{"project_id": projectID}).Decode(&wiki)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &wiki, nil
}

func (r *WikiRepository) GetByID(ctx context.Context, id int64) (*domain.Wiki, error) {
	var wiki domain.Wiki
	err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&wiki)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &wiki, nil
}

func (r *WikiRepository) Create(ctx context.Context, wiki *domain.Wiki) error {
	if wiki.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		wiki.ID = next
	}
	_, err := r.coll.InsertOne(ctx, wiki)
	return err
}

func (r *WikiRepository) Update(ctx context.Context, id int64, updates bson.M) error {
	if len(updates) == 0 {
		return nil
	}
	updates["up_time"] = time.Now().Unix()
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": updates})
	return err
}

func (r *WikiRepository) UpdateEditUID(ctx context.Context, id, uid int64) error {
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{"edit_uid": uid}})
	return err
}
