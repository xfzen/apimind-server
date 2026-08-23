package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ECPDelegationNonceRepository struct{ coll *mongo.Collection }

func NewECPDelegationNonceRepository(db *mongo.Database) (*ECPDelegationNonceRepository, error) {
	coll := db.Collection("ecp_delegation_nonces")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "key", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "expires_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
	})
	if err != nil {
		return nil, err
	}
	return &ECPDelegationNonceRepository{coll: coll}, nil
}

func (r *ECPDelegationNonceRepository) Consume(ctx context.Context, key string, expiresAt time.Time) (bool, error) {
	_, err := r.coll.InsertOne(ctx, bson.M{"key": key, "expires_at": expiresAt.UTC(), "created_at": time.Now().UTC()})
	if mongo.IsDuplicateKeyError(err) {
		return false, nil
	}
	return err == nil, err
}
