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
			Options: options.Index().SetUnique(true),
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

// CountByEmail returns the number of users matching the provided email.
func (r *UserRepository) CountByEmail(ctx context.Context, email string) (int64, error) {
	filter := bson.M{"email": email}
	return r.coll.CountDocuments(ctx, filter)
}

// List returns all users.
func (r *UserRepository) List(ctx context.Context) ([]domain.User, error) {
	cursor, err := r.coll.Find(ctx, bson.M{})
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
	filter := bson.M{"_id": bson.M{"$in": ids}}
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

	cursor, err := r.coll.Find(ctx, bson.M{}, opts)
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

// Count returns the total number of users.
func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	return r.coll.CountDocuments(ctx, bson.M{})
}

// FindByEmail fetches a user by email. For YApi Web compatibility the login
// field is still named "email", but dev users can also type the username.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	filter := bson.M{"$or": []bson.M{{"email": email}, {"username": email}}}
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
	filter := bson.M{"_id": id}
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

// SoftDelete removes a user.
func (r *UserRepository) SoftDelete(ctx context.Context, id int64) error {
	_, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

// Update applies partial updates to a user document.
func (r *UserRepository) Update(ctx context.Context, id int64, updates bson.M) error {
	if len(updates) == 0 {
		return nil
	}
	update := bson.M{"$set": updates}
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": id}, update)
	return err
}

// Search performs fuzzy lookup by email or username.
func (r *UserRepository) Search(ctx context.Context, keyword string, limit int64) ([]domain.User, error) {
	if limit <= 0 {
		limit = 10
	}
	regex := bson.M{"$regex": keyword, "$options": "i"}
	filter := bson.M{"$or": []bson.M{{"email": regex}, {"username": regex}}}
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
