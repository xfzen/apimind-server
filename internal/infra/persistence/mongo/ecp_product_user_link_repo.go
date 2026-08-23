package mongo

import (
	"context"
	"time"

	ecpintegration "apimind/internal/ecp"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ECPProductUserLinkRepository struct{ coll *mongo.Collection }

func NewECPProductUserLinkRepository(db *mongo.Database) (*ECPProductUserLinkRepository, error) {
	coll := db.Collection("ecp_product_user_links")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := ensureIndexes(ctx, coll, []mongo.IndexModel{
		{Keys: bson.D{{Key: "principal_id", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "user_id", Value: 1}}, Options: options.Index().SetUnique(true)},
	}); err != nil {
		return nil, err
	}
	return &ECPProductUserLinkRepository{coll: coll}, nil
}

func (r *ECPProductUserLinkRepository) FindByPrincipal(ctx context.Context, principalID string) (ecpintegration.ProductUserLink, bool, error) {
	var value ecpintegration.ProductUserLink
	err := r.coll.FindOne(ctx, bson.M{"principal_id": principalID}).Decode(&value)
	if err == mongo.ErrNoDocuments {
		return value, false, nil
	}
	return value, err == nil, err
}

func (r *ECPProductUserLinkRepository) Create(ctx context.Context, value ecpintegration.ProductUserLink) error {
	_, err := r.coll.InsertOne(ctx, value)
	return err
}
