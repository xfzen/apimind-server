package mongo

import (
	"context"
	"fmt"
	"time"

	ecpintegration "apimind/internal/ecp"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ECPKeySetRepository struct {
	coll       *mongo.Collection
	instanceID string
}

type ecpKeySetDocument struct {
	InstanceID     string    `bson:"instance_id"`
	Version        uint64    `bson:"version"`
	Algorithm      string    `bson:"algorithm"`
	SigningKeyID   string    `bson:"signing_kid"`
	Payload        []byte    `bson:"payload"`
	Signature      string    `bson:"signature"`
	Acknowledged   bool      `bson:"acknowledged"`
	AcceptedKeyIDs []string  `bson:"accepted_key_ids"`
	StoredAt       time.Time `bson:"stored_at"`
	AcknowledgedAt time.Time `bson:"acknowledged_at,omitempty"`
}

func NewECPKeySetRepository(db *mongo.Database, instanceID string) (*ECPKeySetRepository, error) {
	if db == nil || instanceID == "" {
		return nil, fmt.Errorf("invalid ECP key-set repository configuration")
	}
	coll := db.Collection("ecp_delegation_keysets")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := coll.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "instance_id", Value: 1}, {Key: "version", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return nil, err
	}
	return &ECPKeySetRepository{coll: coll, instanceID: instanceID}, nil
}

func (r *ECPKeySetRepository) Load(ctx context.Context) ([]ecpintegration.StoredKeySet, error) {
	cursor, err := r.coll.Find(ctx, bson.M{"instance_id": r.instanceID}, options.Find().SetSort(bson.D{{Key: "version", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	records := make([]ecpintegration.StoredKeySet, 0)
	for cursor.Next(ctx) {
		var document ecpKeySetDocument
		if err := cursor.Decode(&document); err != nil {
			return nil, err
		}
		records = append(records, ecpintegration.StoredKeySet{
			Version:      document.Version,
			Signed:       connectorv1.SignedKeySet{Algorithm: document.Algorithm, SigningKeyID: document.SigningKeyID, Payload: append([]byte(nil), document.Payload...), Signature: document.Signature},
			Acknowledged: document.Acknowledged, AcceptedKeyIDs: append([]string(nil), document.AcceptedKeyIDs...),
			StoredAt: document.StoredAt, AcknowledgedAt: document.AcknowledgedAt,
		})
	}
	return records, cursor.Err()
}

func (r *ECPKeySetRepository) Save(ctx context.Context, record ecpintegration.StoredKeySet) error {
	_, err := r.coll.InsertOne(ctx, ecpKeySetDocument{
		InstanceID: r.instanceID, Version: record.Version,
		Algorithm: record.Signed.Algorithm, SigningKeyID: record.Signed.SigningKeyID,
		Payload: append([]byte(nil), record.Signed.Payload...), Signature: record.Signed.Signature,
		Acknowledged: record.Acknowledged, AcceptedKeyIDs: append([]string(nil), record.AcceptedKeyIDs...),
		StoredAt: record.StoredAt.UTC(), AcknowledgedAt: record.AcknowledgedAt.UTC(),
	})
	return err
}

func (r *ECPKeySetRepository) MarkAcknowledged(ctx context.Context, version uint64, accepted []string, at time.Time) error {
	result, err := r.coll.UpdateOne(ctx, bson.M{"instance_id": r.instanceID, "version": version}, bson.M{"$set": bson.M{
		"acknowledged": true, "accepted_key_ids": append([]string(nil), accepted...), "acknowledged_at": at.UTC(),
	}})
	if err != nil {
		return err
	}
	if result.MatchedCount != 1 {
		return fmt.Errorf("delegation key set version %d not found", version)
	}
	return nil
}

var _ ecpintegration.KeySetStore = (*ECPKeySetRepository)(nil)
