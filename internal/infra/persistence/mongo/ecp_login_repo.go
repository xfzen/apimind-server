package mongo

import (
	"context"
	"time"

	ecpintegration "apimind/internal/ecp"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ECPLoginTransactionRepository struct{ coll *mongo.Collection }

func NewECPLoginTransactionRepository(db *mongo.Database) (*ECPLoginTransactionRepository, error) {
	coll := db.Collection("ecp_login_transactions")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "handle", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "expires_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
	})
	if err != nil {
		return nil, err
	}
	return &ECPLoginTransactionRepository{coll: coll}, nil
}

func (r *ECPLoginTransactionRepository) Create(ctx context.Context, value ecpintegration.LoginTransaction) error {
	_, err := r.coll.InsertOne(ctx, bson.M{
		"handle": value.Handle, "transaction_id": value.TransactionID, "state": value.State,
		"pkce_verifier": value.PKCEVerifier, "nonce": value.Nonce, "authorization_url": value.AuthorizationURL,
		"expires_at": value.ExpiresAt.UTC(), "created_at": time.Now().UTC(),
	})
	return err
}

func (r *ECPLoginTransactionRepository) Consume(ctx context.Context, handle string, now time.Time) (ecpintegration.LoginTransaction, bool, error) {
	var document struct {
		Handle           string    `bson:"handle"`
		TransactionID    string    `bson:"transaction_id"`
		State            string    `bson:"state"`
		PKCEVerifier     string    `bson:"pkce_verifier"`
		Nonce            string    `bson:"nonce"`
		AuthorizationURL string    `bson:"authorization_url"`
		ExpiresAt        time.Time `bson:"expires_at"`
	}
	err := r.coll.FindOneAndDelete(ctx, bson.M{"handle": handle, "expires_at": bson.M{"$gt": now.UTC()}}).Decode(&document)
	if err == mongo.ErrNoDocuments {
		return ecpintegration.LoginTransaction{}, false, nil
	}
	if err != nil {
		return ecpintegration.LoginTransaction{}, false, err
	}
	return ecpintegration.LoginTransaction{
		Handle: document.Handle, TransactionID: document.TransactionID, State: document.State, PKCEVerifier: document.PKCEVerifier,
		Nonce: document.Nonce, AuthorizationURL: document.AuthorizationURL, ExpiresAt: document.ExpiresAt,
	}, true, nil
}
