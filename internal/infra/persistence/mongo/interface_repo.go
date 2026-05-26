package mongo

import (
	"context"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"apimind/internal/domain"
)

// InterfaceRepository provides CRUD operations for interface definitions.
type InterfaceRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

// NewInterfaceRepository constructs a repository for interface documents.
func NewInterfaceRepository(db *mongo.Database, seq *SequenceStore) (*InterfaceRepository, error) {
	coll := db.Collection("interface")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "uid", Value: 1}}},
		{Keys: bson.D{{Key: "path", Value: 1}, {Key: "method", Value: 1}}},
		{Keys: bson.D{{Key: "project_id", Value: 1}}},
		{Keys: bson.D{{Key: "catid", Value: 1}}},
		{Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "template_key", Value: 1}}},
		{Keys: bson.D{{Key: "project_id", Value: 1}, {Key: "asset_type", Value: 1}}},
	}
	if err := ensureIndexes(ctx, coll, indexes); err != nil {
		return nil, err
	}
	return &InterfaceRepository{coll: coll, seq: seq}, nil
}

// Create inserts a new interface document.
func (r *InterfaceRepository) Create(ctx context.Context, iface *domain.Interface) error {
	if iface.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		iface.ID = next
	}
	_, err := r.coll.InsertOne(ctx, iface)
	return err
}

// Get retrieves an interface by identifier.
func (r *InterfaceRepository) Get(ctx context.Context, id int64) (*domain.Interface, error) {
	filter := bson.M{"_id": id}
	var iface domain.Interface
	err := r.coll.FindOne(ctx, filter).Decode(&iface)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &iface, nil
}

// FindByTemplateKey retrieves a template document by project and stable template key.
func (r *InterfaceRepository) FindByTemplateKey(ctx context.Context, projectID int64, key string) (*domain.Interface, error) {
	filter := bson.M{"project_id": projectID, "template_key": strings.TrimSpace(key)}
	var iface domain.Interface
	err := r.coll.FindOne(ctx, filter).Decode(&iface)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &iface, nil
}

// GetBaseInfo retrieves selected fields for an interface.
func (r *InterfaceRepository) GetBaseInfo(ctx context.Context, id int64, projection bson.M) (*domain.Interface, error) {
	filter := bson.M{"_id": id}
	opts := options.FindOne()
	if len(projection) > 0 {
		opts.SetProjection(projection)
	}
	var iface domain.Interface
	err := r.coll.FindOne(ctx, filter, opts).Decode(&iface)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &iface, nil
}

// ListVariables lists all variable interfaces for a project and method.
func (r *InterfaceRepository) ListVariables(ctx context.Context, projectID int64, method string) ([]domain.Interface, error) {
	filter := bson.M{"project_id": projectID, "type": "var", "method": method}
	opts := options.Find().SetProjection(bson.M{"_id": 1, "path": 1})
	return r.findMany(ctx, filter, opts)
}

// FindByQueryPath finds interfaces matching a query path.
func (r *InterfaceRepository) FindByQueryPath(ctx context.Context, projectID int64, path, method string) ([]domain.Interface, error) {
	filter := bson.M{"project_id": projectID, "query_path.path": path, "method": method}
	return r.findMany(ctx, filter, nil)
}

// FindByPath returns interfaces with identical path and method.
func (r *InterfaceRepository) FindByPath(ctx context.Context, projectID int64, path, method string, projection bson.M) ([]domain.Interface, error) {
	filter := bson.M{"project_id": projectID, "path": path, "method": method}
	opts := options.Find()
	if len(projection) > 0 {
		opts.SetProjection(projection)
	}
	return r.findMany(ctx, filter, opts)
}

// CountByProject counts interfaces for a project.
func (r *InterfaceRepository) CountByProject(ctx context.Context, projectID int64) (int64, error) {
	return r.coll.CountDocuments(ctx, bson.M{"project_id": projectID})
}

// ListByProject returns all interfaces within a project sorted by title.
func (r *InterfaceRepository) ListByProject(ctx context.Context, projectID int64, projection bson.M) ([]domain.Interface, error) {
	filter := bson.M{"project_id": projectID}
	opts := options.Find().SetSort(bson.D{{Key: "title", Value: 1}})
	if len(projection) > 0 {
		opts.SetProjection(projection)
	}
	return r.findMany(ctx, filter, opts)
}

// ListByProjectWithPage returns paginated interfaces for a project.
func (r *InterfaceRepository) ListByProjectWithPage(ctx context.Context, projectID, page, limit int64) ([]domain.Interface, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	filter := bson.M{"project_id": projectID}
	opts := options.Find().
		SetSort(bson.D{{Key: "title", Value: 1}}).
		SetSkip((page - 1) * limit).
		SetLimit(limit)
	return r.findMany(ctx, filter, opts)
}

// Count returns the number of interfaces matching the supplied filter.
func (r *InterfaceRepository) Count(ctx context.Context, filter bson.M) (int64, error) {
	return r.coll.CountDocuments(ctx, filter)
}

// CountAll returns the total number of interfaces.
func (r *InterfaceRepository) CountAll(ctx context.Context) (int64, error) {
	return r.coll.CountDocuments(ctx, bson.M{})
}

// ListByCategory returns interfaces under a category ordered by index.
func (r *InterfaceRepository) ListByCategory(ctx context.Context, catID int64, projection bson.M) ([]domain.Interface, error) {
	filter := bson.M{"catid": catID}
	opts := options.Find().SetSort(bson.D{{Key: "index", Value: 1}})
	if len(projection) > 0 {
		opts.SetProjection(projection)
	}
	return r.findMany(ctx, filter, opts)
}

// ListByCategoryWithPage returns paginated interfaces for a category.
func (r *InterfaceRepository) ListByCategoryWithPage(ctx context.Context, catID, page, limit int64) ([]domain.Interface, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	filter := bson.M{"catid": catID}
	opts := options.Find().
		SetSort(bson.D{{Key: "index", Value: 1}}).
		SetSkip((page - 1) * limit).
		SetLimit(limit)
	return r.findMany(ctx, filter, opts)
}

// ListByOptionWithPage supports paginated queries using caller-supplied filters.
func (r *InterfaceRepository) ListByOptionWithPage(ctx context.Context, filter bson.M, page, limit int64) ([]domain.Interface, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "index", Value: 1}}).
		SetSkip((page - 1) * limit).
		SetLimit(limit)
	return r.findMany(ctx, filter, opts)
}

// ListByStatus returns interfaces filtered by open status.
func (r *InterfaceRepository) ListByStatus(ctx context.Context, catID int64, status string) ([]domain.Interface, error) {
	filter := bson.M{"catid": catID}
	if status == "open" {
		filter["api_opened"] = true
	}
	opts := options.Find().SetSort(bson.D{{Key: "title", Value: 1}})
	return r.findMany(ctx, filter, opts)
}

// SoftDelete removes an interface.
func (r *InterfaceRepository) SoftDelete(ctx context.Context, id int64) error {
	_, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

// SoftDeleteByCategory removes interfaces under a category.
func (r *InterfaceRepository) SoftDeleteByCategory(ctx context.Context, catID int64) error {
	_, err := r.coll.DeleteMany(ctx, bson.M{"catid": catID})
	return err
}

// SoftDeleteByProject removes interfaces under a project.
func (r *InterfaceRepository) SoftDeleteByProject(ctx context.Context, projectID int64) error {
	_, err := r.coll.DeleteMany(ctx, bson.M{"project_id": projectID})
	return err
}

// Update applies changes to an interface document.
func (r *InterfaceRepository) Update(ctx context.Context, id int64, updateFields bson.M) error {
	if len(updateFields) == 0 {
		return nil
	}
	updateFields["up_time"] = time.Now().Unix()
	update := bson.M{"$set": updateFields}
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": id}, update)
	return err
}

// UpdateEditUID updates the edit uid field.
func (r *InterfaceRepository) UpdateEditUID(ctx context.Context, id, uid int64) error {
	update := bson.M{"$set": bson.M{"edit_uid": uid}}
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": id}, update)
	return err
}

// FindByCustomFieldValue retrieves interfaces by custom field value within a project.
func (r *InterfaceRepository) FindByCustomFieldValue(ctx context.Context, projectID int64, value string) ([]domain.Interface, error) {
	filter := bson.M{"project_id": projectID, "custom_field_value": value}
	return r.findMany(ctx, filter, nil)
}

// UpdateIndex sets ordering index for an interface.
func (r *InterfaceRepository) UpdateIndex(ctx context.Context, id, index int64) error {
	update := bson.M{"$set": bson.M{"index": index}}
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": id}, update)
	return err
}

// Search performs fuzzy search across title and path.
func (r *InterfaceRepository) Search(ctx context.Context, keyword string, limit int64) ([]domain.Interface, error) {
	if limit <= 0 {
		limit = 10
	}
	regex := bson.M{"$regex": keyword, "$options": "i"}
	filter := bson.M{"$or": []bson.M{{"title": regex}, {"path": regex}}}
	opts := options.Find().SetLimit(limit)
	return r.findMany(ctx, filter, opts)
}

// SearchByProject performs fuzzy title/path search constrained to one project.
func (r *InterfaceRepository) SearchByProject(ctx context.Context, projectID int64, keyword string, limit int64) ([]domain.Interface, error) {
	if limit <= 0 {
		limit = 20
	}
	filter := interfaceSearchByProjectFilter(projectID, keyword)
	opts := options.Find().SetSort(bson.D{{Key: "up_time", Value: -1}}).SetLimit(limit)
	return r.findMany(ctx, filter, opts)
}

// ListTemplates lists Markdown template documents within a template project.
func (r *InterfaceRepository) ListTemplates(ctx context.Context, projectID int64, assetType, keyword string, limit int64) ([]domain.Interface, error) {
	if limit <= 0 {
		limit = 100
	}
	filter := bson.M{
		"project_id": projectID,
		"asset_type": bson.M{"$ne": ""},
	}
	if assetType = strings.TrimSpace(assetType); assetType != "" {
		filter["asset_type"] = assetType
	}
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		regex := bson.M{"$regex": keyword, "$options": "i"}
		filter["$or"] = []bson.M{
			{"title": regex},
			{"template_key": regex},
			{"desc": regex},
		}
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "catid", Value: 1}, {Key: "index", Value: 1}, {Key: "title", Value: 1}}).
		SetLimit(limit)
	return r.findMany(ctx, filter, opts)
}

func interfaceSearchByProjectFilter(projectID int64, keyword string) bson.M {
	regex := bson.M{"$regex": strings.TrimSpace(keyword), "$options": "i"}
	return bson.M{
		"project_id": projectID,
		"$or":        []bson.M{{"title": regex}, {"path": regex}},
	}
}

func (r *InterfaceRepository) findMany(ctx context.Context, filter bson.M, opts *options.FindOptions) ([]domain.Interface, error) {
	cursor, err := r.coll.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var list []domain.Interface
	if err := cursor.All(ctx, &list); err != nil {
		return nil, err
	}
	return list, nil
}
