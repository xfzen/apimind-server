package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"apimind/internal/domain"
)

// GroupRepository encapsulates persistence for groups.
type GroupRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

// NewGroupRepository constructs a GroupRepository and ensures indexes.
func NewGroupRepository(db *mongo.Database, seq *SequenceStore) (*GroupRepository, error) {
	coll := db.Collection("group")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "uid", Value: 1}}},
		{Keys: bson.D{{Key: "group_name", Value: 1}}},
	}
	if err := ensureIndexes(ctx, coll, indexes); err != nil {
		return nil, err
	}
	return &GroupRepository{coll: coll, seq: seq}, nil
}

// Create inserts a new group document.
func (r *GroupRepository) Create(ctx context.Context, group *domain.Group) error {
	if group.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		group.ID = next
	}
	_, err := r.coll.InsertOne(ctx, group)
	return err
}

// UpdateMemberProfile updates username and email for all groups containing the user.
func (r *GroupRepository) UpdateMemberProfile(ctx context.Context, uid int64, username, email string) error {
	update := bson.M{
		"$set": bson.M{
			"members.$[member].username": username,
			"members.$[member].email":    email,
		},
	}
	arrayFilter := options.Update().SetArrayFilters(options.ArrayFilters{Filters: []interface{}{bson.M{"member.uid": uid}}})
	_, err := r.coll.UpdateMany(ctx, bson.M{"members.uid": uid}, update, arrayFilter)
	return err
}

// Get fetches a group by identifier.
func (r *GroupRepository) Get(ctx context.Context, id int64) (*domain.Group, error) {
	filter := bson.M{"_id": id}
	var group domain.Group
	err := r.coll.FindOne(ctx, filter).Decode(&group)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &group, nil
}

// FindByName fetches a group by exact group name.
func (r *GroupRepository) FindByName(ctx context.Context, name string) (*domain.Group, error) {
	filter := bson.M{"group_name": name}
	var group domain.Group
	err := r.coll.FindOne(ctx, filter).Decode(&group)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &group, nil
}

// GetPrivateByUID returns the private group for the specified user.
func (r *GroupRepository) GetPrivateByUID(ctx context.Context, uid int64) (*domain.Group, error) {
	filter := bson.M{"uid": uid, "type": "private"}
	var group domain.Group
	err := r.coll.FindOne(ctx, filter).Decode(&group)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &group, nil
}

// GetSummaryByID returns group base information.
func (r *GroupRepository) GetSummaryByID(ctx context.Context, id int64) (*domain.Group, error) {
	return r.Get(ctx, id)
}

// CountByName checks for duplicate group names.
func (r *GroupRepository) CountByName(ctx context.Context, name string) (int64, error) {
	return r.coll.CountDocuments(ctx, bson.M{"group_name": name})
}

// CountPublic returns the number of public groups.
func (r *GroupRepository) CountPublic(ctx context.Context) (int64, error) {
	return r.coll.CountDocuments(ctx, bson.M{"type": "public"})
}

// AddMembers appends members to the group.
func (r *GroupRepository) AddMembers(ctx context.Context, groupID int64, members []domain.GroupMember) error {
	if len(members) == 0 {
		return nil
	}
	docs := make([]interface{}, len(members))
	for i := range members {
		docs[i] = members[i]
	}
	update := bson.M{"$push": bson.M{"members": bson.M{"$each": docs}}}
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": groupID}, update)
	return err
}

// RemoveMember removes a member from the group.
func (r *GroupRepository) RemoveMember(ctx context.Context, groupID, uid int64) error {
	update := bson.M{"$pull": bson.M{"members": bson.M{"uid": uid}}}
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": groupID}, update)
	return err
}

// ChangeMemberRole updates a member's role.
func (r *GroupRepository) ChangeMemberRole(ctx context.Context, groupID, uid int64, role string) error {
	update := bson.M{"$set": bson.M{"members.$[member].role": role}}
	opts := options.Update().SetArrayFilters(options.ArrayFilters{Filters: []interface{}{bson.M{"member.uid": uid}}})
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": groupID, "members.uid": uid}, update, opts)
	return err
}

// CountMemberOccurrences checks if a member already exists in group.
func (r *GroupRepository) CountMemberOccurrences(ctx context.Context, groupID, uid int64) (int64, error) {
	filter := bson.M{"_id": groupID, "members.uid": uid}
	return r.coll.CountDocuments(ctx, filter)
}

func visibleWorkspaceListFilter() bson.M {
	return bson.M{"type": bson.M{"$in": []string{"public", "system"}}}
}

// ListPublic returns all workspaces that should appear in the original workspace UI.
func (r *GroupRepository) ListPublic(ctx context.Context) ([]domain.Group, error) {
	cursor, err := r.coll.Find(ctx, visibleWorkspaceListFilter())
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var groups []domain.Group
	if err := cursor.All(ctx, &groups); err != nil {
		return nil, err
	}
	return groups, nil
}

// Search performs fuzzy lookup by group name.
func (r *GroupRepository) Search(ctx context.Context, keyword string, limit int64) ([]domain.Group, error) {
	if limit <= 0 {
		limit = 10
	}
	regex := bson.M{"$regex": keyword, "$options": "i"}
	cursor, err := r.coll.Find(ctx, bson.M{"group_name": regex}, options.Find().SetLimit(limit))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var groups []domain.Group
	if err := cursor.All(ctx, &groups); err != nil {
		return nil, err
	}
	return groups, nil
}

// GetAuthorizedList returns groups accessible for a user.
func (r *GroupRepository) GetAuthorizedList(ctx context.Context, uid int64) ([]domain.Group, error) {
	filter := bson.M{"$or": []bson.M{
		{"members.uid": uid, "type": "public"},
		{"type": "public", "uid": uid},
	}}
	cursor, err := r.coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var groups []domain.Group
	if err := cursor.All(ctx, &groups); err != nil {
		return nil, err
	}
	return groups, nil
}

// FindByIDs returns public groups by their identifiers.
func (r *GroupRepository) FindByIDs(ctx context.Context, ids []int64) ([]domain.Group, error) {
	filter := bson.M{"_id": bson.M{"$in": ids}, "type": "public"}
	cursor, err := r.coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var groups []domain.Group
	if err := cursor.All(ctx, &groups); err != nil {
		return nil, err
	}
	return groups, nil
}

// SoftDelete removes the group.
func (r *GroupRepository) SoftDelete(ctx context.Context, id int64) error {
	_, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

// Update modifies group metadata.
func (r *GroupRepository) Update(ctx context.Context, id int64, updates bson.M) error {
	if len(updates) == 0 {
		return nil
	}
	update := bson.M{"$set": updates}
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": id}, update)
	return err
}

// FindByCustomFieldName returns group identifiers where custom field 1 matches and is enabled.
func (r *GroupRepository) FindByCustomFieldName(ctx context.Context, name string) ([]int64, error) {
	filter := bson.M{"custom_field1.name": name, "custom_field1.enable": true}
	opts := options.Find().SetProjection(bson.M{"_id": 1})
	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	type idOnly struct {
		ID int64 `bson:"_id"`
	}
	var idsOnly []idOnly
	if err := cursor.All(ctx, &idsOnly); err != nil {
		return nil, err
	}
	ids := make([]int64, len(idsOnly))
	for i, v := range idsOnly {
		ids[i] = v.ID
	}
	return ids, nil
}
