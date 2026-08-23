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

func (r *ECPAuditOutboxRepository) Pending(ctx context.Context, limit int, now time.Time) ([]ecpintegration.AuditRecord, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	cursor, err := r.coll.Find(ctx, bson.M{"status": bson.M{"$in": []string{"pending", "retry"}}, "next_attempt_at": bson.M{"$lte": now}}, options.Find().SetSort(bson.D{{Key: "next_attempt_at", Value: 1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var documents []struct {
		OperationID  string            `bson:"operation_id"`
		Action       string            `bson:"action"`
		ResourceType string            `bson:"resource_type"`
		ResourceID   string            `bson:"resource_id"`
		Outcome      string            `bson:"outcome"`
		OccurredAt   time.Time         `bson:"occurred_at"`
		SafeDiff     map[string]string `bson:"safe_diff"`
		Attempts     int               `bson:"attempts"`
	}
	if err := cursor.All(ctx, &documents); err != nil {
		return nil, err
	}
	values := make([]ecpintegration.AuditRecord, len(documents))
	for index, value := range documents {
		values[index] = ecpintegration.AuditRecord{OperationID: value.OperationID, Action: value.Action, ResourceType: value.ResourceType, ResourceID: value.ResourceID, Outcome: value.Outcome, OccurredAt: value.OccurredAt, SafeDiff: value.SafeDiff, Attempts: value.Attempts}
	}
	return values, nil
}

func (r *ECPAuditOutboxRepository) MarkSent(ctx context.Context, operationIDs []string, sentAt time.Time) error {
	if len(operationIDs) == 0 {
		return nil
	}
	_, err := r.coll.UpdateMany(ctx, bson.M{"operation_id": bson.M{"$in": operationIDs}}, bson.M{"$set": bson.M{"status": "sent", "sent_at": sentAt}})
	return err
}

func (r *ECPAuditOutboxRepository) MarkRetry(ctx context.Context, operationID string, attempts int, nextAttempt time.Time) error {
	_, err := r.coll.UpdateOne(ctx, bson.M{"operation_id": operationID, "status": bson.M{"$ne": "sent"}}, bson.M{"$set": bson.M{"status": "retry", "attempts": attempts, "next_attempt_at": nextAttempt}})
	return err
}
