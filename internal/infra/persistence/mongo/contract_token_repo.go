package mongo

import (
	"context"
	"strings"
	"time"

	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// ContractTokenRepository manages scoped MCP contract tokens.
type ContractTokenRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

// NewContractTokenRepository constructs the contract token repository.
func NewContractTokenRepository(db *mongo.Database, seq *SequenceStore) (*ContractTokenRepository, error) {
	coll := db.Collection("contract_token")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "token_hash", Value: 1}}},
		{Keys: bson.D{{Key: "enabled", Value: 1}}},
		{Keys: bson.D{{Key: "project_ids", Value: 1}}},
	}
	if err := ensureIndexes(ctx, coll, indexes); err != nil {
		return nil, err
	}
	return &ContractTokenRepository{coll: coll, seq: seq}, nil
}

// FindEnabledByHash resolves an enabled token by its SHA-256 hash.
func (r *ContractTokenRepository) FindEnabledByHash(ctx context.Context, tokenHash string) (*domain.ContractToken, error) {
	filter := enabledContractTokenFilter(tokenHash)
	var tok domain.ContractToken
	err := r.coll.FindOne(ctx, filter).Decode(&tok)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &tok, nil
}

func enabledContractTokenFilter(tokenHash string) bson.M {
	return bson.M{"token_hash": strings.TrimSpace(tokenHash), "enabled": true}
}
