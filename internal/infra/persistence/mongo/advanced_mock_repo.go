package mongo

import (
	"context"
	"time"

	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type AdvancedMockRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

func NewAdvancedMockRepository(db *mongo.Database, seq *SequenceStore) (*AdvancedMockRepository, error) {
	coll := db.Collection("adv_mock")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := ensureIndexes(ctx, coll, []mongo.IndexModel{
		{Keys: bson.D{{Key: "interface_id", Value: 1}}},
		{Keys: bson.D{{Key: "project_id", Value: 1}}},
	}); err != nil {
		return nil, err
	}
	return &AdvancedMockRepository{coll: coll, seq: seq}, nil
}

func (r *AdvancedMockRepository) Get(ctx context.Context, interfaceID int64) (*domain.AdvancedMock, error) {
	var item domain.AdvancedMock
	err := r.coll.FindOne(ctx, bson.M{"interface_id": interfaceID}).Decode(&item)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *AdvancedMockRepository) Upsert(ctx context.Context, item *domain.AdvancedMock) error {
	existing, err := r.Get(ctx, item.InterfaceID)
	if err != nil {
		return err
	}
	if existing != nil {
		item.ID = existing.ID
	}
	if item.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		item.ID = next
	}
	item.UpTime = time.Now().Unix()
	update := bson.M{
		"$setOnInsert": bson.M{"_id": item.ID},
		"$set": bson.M{
			"interface_id": item.InterfaceID,
			"project_id":   item.ProjectID,
			"enable":       item.Enable,
			"mock_script":  item.MockScript,
			"uid":          item.UID,
			"up_time":      item.UpTime,
		},
	}
	_, err = r.coll.UpdateOne(ctx, bson.M{"interface_id": item.InterfaceID}, update, options.Update().SetUpsert(true))
	return err
}

func (r *AdvancedMockRepository) DeleteByInterface(ctx context.Context, interfaceID int64) error {
	_, err := r.coll.DeleteMany(ctx, bson.M{"interface_id": interfaceID})
	return err
}

func (r *AdvancedMockRepository) DeleteByProject(ctx context.Context, projectID int64) error {
	_, err := r.coll.DeleteMany(ctx, bson.M{"project_id": projectID})
	return err
}

type AdvancedMockCaseRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

func NewAdvancedMockCaseRepository(db *mongo.Database, seq *SequenceStore) (*AdvancedMockCaseRepository, error) {
	coll := db.Collection("adv_mock_case")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := ensureIndexes(ctx, coll, []mongo.IndexModel{
		{Keys: bson.D{{Key: "interface_id", Value: 1}}},
		{Keys: bson.D{{Key: "project_id", Value: 1}}},
	}); err != nil {
		return nil, err
	}
	return &AdvancedMockCaseRepository{coll: coll, seq: seq}, nil
}

func (r *AdvancedMockCaseRepository) Create(ctx context.Context, item *domain.AdvancedMockCase) error {
	if item.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		item.ID = next
	}
	item.UpTime = time.Now().Unix()
	_, err := r.coll.InsertOne(ctx, item)
	return err
}

func (r *AdvancedMockCaseRepository) Get(ctx context.Context, id int64) (*domain.AdvancedMockCase, error) {
	var item domain.AdvancedMockCase
	err := r.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&item)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *AdvancedMockCaseRepository) FindOne(ctx context.Context, filter bson.M) (*domain.AdvancedMockCase, error) {
	var item domain.AdvancedMockCase
	err := r.coll.FindOne(ctx, filter).Decode(&item)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *AdvancedMockCaseRepository) ListByInterface(ctx context.Context, interfaceID int64, filter bson.M) ([]domain.AdvancedMockCase, error) {
	if filter == nil {
		filter = bson.M{}
	}
	filter["interface_id"] = interfaceID
	cursor, err := r.coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var list []domain.AdvancedMockCase
	if err := cursor.All(ctx, &list); err != nil {
		return nil, err
	}
	return list, nil
}

func (r *AdvancedMockCaseRepository) Update(ctx context.Context, id int64, updates bson.M) error {
	updates["up_time"] = time.Now().Unix()
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": updates})
	return err
}

func (r *AdvancedMockCaseRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *AdvancedMockCaseRepository) DeleteByInterface(ctx context.Context, interfaceID int64) error {
	_, err := r.coll.DeleteMany(ctx, bson.M{"interface_id": interfaceID})
	return err
}

func (r *AdvancedMockCaseRepository) DeleteByProject(ctx context.Context, projectID int64) error {
	_, err := r.coll.DeleteMany(ctx, bson.M{"project_id": projectID})
	return err
}
