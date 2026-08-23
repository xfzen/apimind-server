package mongo

import (
	"context"
	"time"

	ecpintegration "apimind/internal/ecp"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ECPAuditOutboxRepository struct{ coll *mongo.Collection }

func NewECPAuditOutboxRepository(db *mongo.Database) (*ECPAuditOutboxRepository, error) {
	coll := db.Collection("ecp_audit_outbox")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := coll.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "operation_id", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "status", Value: 1}, {Key: "next_attempt_at", Value: 1}}},
	})
	if err != nil {
		return nil, err
	}
	return &ECPAuditOutboxRepository{coll: coll}, nil
}

func (r *ECPAuditOutboxRepository) Enqueue(ctx context.Context, value ecpintegration.AuditRecord) error {
	if value.OccurredAt.IsZero() {
		value.OccurredAt = time.Now().UTC()
	}
	_, err := r.coll.UpdateOne(ctx, bson.M{"operation_id": value.OperationID}, bson.M{"$setOnInsert": bson.M{
		"operation_id": value.OperationID, "action": value.Action, "resource_type": value.ResourceType,
		"resource_id": value.ResourceID, "outcome": value.Outcome, "occurred_at": value.OccurredAt,
		"safe_diff": value.SafeDiff, "status": "pending", "attempts": 0, "next_attempt_at": value.OccurredAt,
	}}, options.Update().SetUpsert(true))
	return err
}
