package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"apimind/internal/domain"
)

// TokenRepository manages project tokens.
type TokenRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

// NewTokenRepository constructs the repository and ensures indexes.
func NewTokenRepository(db *mongo.Database, seq *SequenceStore) (*TokenRepository, error) {
	coll := db.Collection("token")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "project_id", Value: 1}}},
	}
	if err := ensureIndexes(ctx, coll, indexes); err != nil {
		return nil, err
	}
	return &TokenRepository{coll: coll, seq: seq}, nil
}

// Create inserts a new token entry.
func (r *TokenRepository) Create(ctx context.Context, token *domain.Token) error {
	if token.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		token.ID = next
	}
	_, err := r.coll.InsertOne(ctx, token)
	return err
}

// GetByProjectID fetches a token by project identifier.
func (r *TokenRepository) GetByProjectID(ctx context.Context, projectID int64) (*domain.Token, error) {
	filter := withNotDeleted(bson.M{"project_id": projectID})
	var token domain.Token
	err := r.coll.FindOne(ctx, filter).Decode(&token)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &token, nil
}

// FindProjectIDByToken resolves project id by token value.
func (r *TokenRepository) FindProjectIDByToken(ctx context.Context, token string) (int64, error) {
	filter := withNotDeleted(bson.M{"token": token})
	opts := options.FindOne().SetProjection(bson.M{"project_id": 1})
	var doc domain.Token
	err := r.coll.FindOne(ctx, filter, opts).Decode(&doc)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return 0, nil
		}
		return 0, err
	}
	return doc.ProjectID, nil
}

// UpdateToken upserts the token for a project.
func (r *TokenRepository) UpdateToken(ctx context.Context, projectID int64, tokenValue string) error {
	update := bson.M{"$set": bson.M{"token": tokenValue}, "$unset": bson.M{"deleted_at": ""}}
	res, err := r.coll.UpdateOne(ctx, bson.M{"project_id": projectID}, update)
	if err != nil {
		return err
	}
	if res.MatchedCount > 0 {
		return nil
	}
	token := domain.Token{ProjectID: projectID, Token: tokenValue}
	if token.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		token.ID = next
	}
	_, err = r.coll.InsertOne(ctx, token)
	return err
}

// SoftDelete marks a token as deleted.
func (r *TokenRepository) SoftDelete(ctx context.Context, projectID int64) error {
	update := bson.M{"$set": bson.M{"deleted_at": nowPtr()}}
	_, err := r.coll.UpdateOne(ctx, withNotDeleted(bson.M{"project_id": projectID}), update)
	return err
}
