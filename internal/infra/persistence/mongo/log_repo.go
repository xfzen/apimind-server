package mongo

import (
	"context"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"apimind/internal/domain"
)

// LogRepository manages persistence for operation logs.
type LogRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

// NewLogRepository constructs a repository for logs and ensures indexes.
func NewLogRepository(db *mongo.Database, seq *SequenceStore) (*LogRepository, error) {
	coll := db.Collection("log")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "uid", Value: 1}}},
		{Keys: bson.D{{Key: "typeid", Value: 1}, {Key: "type", Value: 1}}},
	}
	if err := ensureIndexes(ctx, coll, indexes); err != nil {
		return nil, err
	}
	return &LogRepository{coll: coll, seq: seq}, nil
}

// Create inserts a new log entry.
func (r *LogRepository) Create(ctx context.Context, log *domain.Log) error {
	if log.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		log.ID = next
	}
	if log.AddTime == 0 {
		log.AddTime = time.Now().Unix()
	}
	_, err := r.coll.InsertOne(ctx, log)
	return err
}

// SoftDelete marks a log entry as deleted.
func (r *LogRepository) SoftDelete(ctx context.Context, id int64) error {
	update := bson.M{"$set": bson.M{"deleted_at": nowPtr()}}
	_, err := r.coll.UpdateOne(ctx, withNotDeleted(bson.M{"_id": id}), update)
	return err
}

// List returns logs by type and identifier.
func (r *LogRepository) List(ctx context.Context, typeID int64, logType string) ([]domain.Log, error) {
	filter := withNotDeleted(bson.M{"typeid": typeID, "type": logType})
	cursor, err := r.coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var logs []domain.Log
	if err := cursor.All(ctx, &logs); err != nil {
		return nil, err
	}
	return logs, nil
}

// ListWithPaging provides paginated log records with optional filtering.
func (r *LogRepository) ListWithPaging(ctx context.Context, typeID int64, logType string, page, limit int64, selector string) ([]domain.Log, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	filter := bson.M{"type": logType, "typeid": typeID}
	if selector == "wiki" {
		filter["data.type"] = selector
	} else if selector != "" {
		if v, err := strconv.ParseInt(selector, 10, 64); err == nil {
			filter["data.interface_id"] = v
		}
	}
	cursor, err := r.coll.Find(ctx, withNotDeleted(filter), options.Find().
		SetSort(bson.D{{Key: "add_time", Value: -1}}).
		SetSkip((page-1)*limit).
		SetLimit(limit))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var logs []domain.Log
	if err := cursor.All(ctx, &logs); err != nil {
		return nil, err
	}
	return logs, nil
}

// ListWithPagingByGroup aggregates logs for groups and associated projects.
func (r *LogRepository) ListWithPagingByGroup(ctx context.Context, groupID int64, projectIDs []int64, page, limit int64) ([]domain.Log, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	filter := bson.M{"$or": []bson.M{
		{"type": "project", "typeid": bson.M{"$in": projectIDs}},
		{"type": "group", "typeid": groupID},
	}}
	cursor, err := r.coll.Find(ctx, withNotDeleted(filter), options.Find().
		SetSort(bson.D{{Key: "add_time", Value: -1}}).
		SetSkip((page-1)*limit).
		SetLimit(limit))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var logs []domain.Log
	if err := cursor.All(ctx, &logs); err != nil {
		return nil, err
	}
	return logs, nil
}

// CountByGroup returns total logs for group and related projects.
func (r *LogRepository) CountByGroup(ctx context.Context, groupID int64, projectIDs []int64) (int64, error) {
	filter := withNotDeleted(bson.M{"$or": []bson.M{
		{"type": "project", "typeid": bson.M{"$in": projectIDs}},
		{"type": "group", "typeid": groupID},
	}})
	return r.coll.CountDocuments(ctx, filter)
}

// Count returns total logs matching filters.
func (r *LogRepository) Count(ctx context.Context, typeID int64, logType, selector string) (int64, error) {
	filter := bson.M{"type": logType, "typeid": typeID}
	if selector == "wiki" {
		filter["data.type"] = selector
	} else if selector != "" {
		if v, err := strconv.ParseInt(selector, 10, 64); err == nil {
			filter["data.interface_id"] = v
		}
	}
	return r.coll.CountDocuments(ctx, withNotDeleted(filter))
}

// ListLatestByCategory returns the latest log for a category or interface filter.
func (r *LogRepository) ListLatestByCategory(ctx context.Context, typeID int64, logType string, interfaceID *int64) ([]domain.Log, error) {
	filter := bson.M{"type": logType, "typeid": typeID}
	if interfaceID != nil {
		filter["data.interface_id"] = *interfaceID
	}
	cursor, err := r.coll.Find(ctx, withNotDeleted(filter), options.Find().
		SetSort(bson.D{{Key: "add_time", Value: -1}}).
		SetLimit(1).
		SetProjection(bson.M{"uid": 1, "content": 1, "type": 1, "username": 1, "typeid": 1, "add_time": 1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var logs []domain.Log
	if err := cursor.All(ctx, &logs); err != nil {
		return nil, err
	}
	return logs, nil
}
