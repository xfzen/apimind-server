package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"apimind/internal/domain"
)

// UserRepository handles persistence for user documents.
type UserRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

// NewUserRepository constructs a UserRepository and ensures indexes exist.
func NewUserRepository(db *mongo.Database, seq *SequenceStore) (*UserRepository, error) {
	coll := db.Collection("user")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	indexes := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "username", Value: 1}},
		},
		{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true).SetPartialFilterExpression(bson.M{"deleted_at": bson.M{"$exists": false}}),
		},
	}

	if err := ensureIndexes(ctx, coll, indexes); err != nil {
		return nil, err
	}

	return &UserRepository{coll: coll, seq: seq}, nil
}

// Create persists a new user document.
func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	if user.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		user.ID = next
	}
	_, err := r.coll.InsertOne(ctx, user)
	return err
}

// CountByEmail returns the number of active users matching the provided email.
func (r *UserRepository) CountByEmail(ctx context.Context, email string) (int64, error) {
	filter := withNotDeleted(bson.M{"email": email})
	return r.coll.CountDocuments(ctx, filter)
}

// List returns all active users.
func (r *UserRepository) List(ctx context.Context) ([]domain.User, error) {
	cursor, err := r.coll.Find(ctx, withNotDeleted(nil))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []domain.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}
	return users, nil
}

// FindByIDs retrieves users by their identifiers.
func (r *UserRepository) FindByIDs(ctx context.Context, ids []int64) ([]domain.User, error) {
	filter := withNotDeleted(bson.M{"_id": bson.M{"$in": ids}})
	cursor, err := r.coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []domain.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}
	return users, nil
}

// ListWithPaging fetches users by page.
func (r *UserRepository) ListWithPaging(ctx context.Context, page, limit int64) ([]domain.User, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "_id", Value: -1}}).
		SetSkip((page - 1) * limit).
		SetLimit(limit)

	cursor, err := r.coll.Find(ctx, withNotDeleted(nil), opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []domain.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}
	return users, nil
}

// Count returns the total number of active users.
func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	return r.coll.CountDocuments(ctx, withNotDeleted(nil))
}

// FindByEmail fetches a user by email.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	filter := withNotDeleted(bson.M{"email": email})
	var user domain.User
	err := r.coll.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// FindByID fetches a user by identifier.
func (r *UserRepository) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	filter := withNotDeleted(bson.M{"_id": id})
	var user domain.User
	err := r.coll.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// SoftDelete marks a user as deleted.
func (r *UserRepository) SoftDelete(ctx context.Context, id int64) error {
	update := bson.M{"$set": bson.M{"deleted_at": nowPtr()}}
	_, err := r.coll.UpdateOne(ctx, withNotDeleted(bson.M{"_id": id}), update)
	return err
}

// Update applies partial updates to a user document.
func (r *UserRepository) Update(ctx context.Context, id int64, updates bson.M) error {
	if len(updates) == 0 {
		return nil
	}
	update := bson.M{"$set": updates}
	_, err := r.coll.UpdateOne(ctx, withNotDeleted(bson.M{"_id": id}), update)
	return err
}

// Search performs fuzzy lookup by email or username.
func (r *UserRepository) Search(ctx context.Context, keyword string, limit int64) ([]domain.User, error) {
	if limit <= 0 {
		limit = 10
	}
	regex := bson.M{"$regex": keyword, "$options": "i"}
	filter := withNotDeleted(bson.M{"$or": []bson.M{{"email": regex}, {"username": regex}}})
	opts := options.Find().SetLimit(limit).SetProjection(bson.M{"passsalt": 0, "password": 0})
	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []domain.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}
	return users, nil
}
