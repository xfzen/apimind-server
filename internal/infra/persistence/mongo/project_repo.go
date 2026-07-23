package mongo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"apimind/internal/domain"
)

// ProjectRepository manages persistence for projects.
type ProjectRepository struct {
	coll *mongo.Collection
	seq  *SequenceStore
}

// NewProjectRepository constructs the repository and ensures indexes.
func NewProjectRepository(db *mongo.Database, seq *SequenceStore) (*ProjectRepository, error) {
	coll := db.Collection("project")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	indexes := []mongo.IndexModel{
		{Keys: bson.D{{Key: "uid", Value: 1}}},
		{Keys: bson.D{{Key: "name", Value: 1}}},
		{Keys: bson.D{{Key: "group_id", Value: 1}}},
		{Keys: bson.D{{Key: "group_id", Value: 1}, {Key: "name", Value: 1}}},
		{Keys: bson.D{{Key: "group_id", Value: 1}, {Key: "kind", Value: 1}}},
		{Keys: bson.D{{Key: "kind", Value: 1}}},
	}
	if err := ensureIndexes(ctx, coll, indexes); err != nil {
		return nil, err
	}
	return &ProjectRepository{coll: coll, seq: seq}, nil
}

// Create inserts a new project document.
func (r *ProjectRepository) Create(ctx context.Context, project *domain.Project) error {
	if project.ID == 0 {
		next, err := r.seq.Next(ctx, r.coll.Name())
		if err != nil {
			return err
		}
		project.ID = next
	}
	_, err := r.coll.InsertOne(ctx, project)
	return err
}

// UpdateMemberProfile updates username/email for members across projects.
func (r *ProjectRepository) UpdateMemberProfile(ctx context.Context, uid int64, username, email string) error {
	update := bson.M{"$set": bson.M{
		"members.$[member].username": username,
		"members.$[member].email":    email,
	}}
	opts := options.Update().SetArrayFilters(options.ArrayFilters{Filters: []interface{}{bson.M{"member.uid": uid}}})
	_, err := r.coll.UpdateMany(ctx, bson.M{"members.uid": uid}, update, opts)
	return err
}

// Get retrieves a project by identifier.
func (r *ProjectRepository) Get(ctx context.Context, id int64) (*domain.Project, error) {
	filter := bson.M{"_id": id}
	var project domain.Project
	err := r.coll.FindOne(ctx, filter).Decode(&project)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	r.cleanEnv(&project)
	return &project, nil
}

// FindByGroupAndName retrieves a project by workspace/group and exact project name.
func (r *ProjectRepository) FindByGroupAndName(ctx context.Context, groupID int64, name string) (*domain.Project, error) {
	filter := bson.M{"group_id": groupID, "name": name}
	var project domain.Project
	err := r.coll.FindOne(ctx, filter).Decode(&project)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	r.cleanEnv(&project)
	return &project, nil
}

// FindByGroupAndKind retrieves the first project by workspace/group and project kind.
func (r *ProjectRepository) FindByGroupAndKind(ctx context.Context, groupID int64, kind string) (*domain.Project, error) {
	filter := bson.M{"group_id": groupID, "kind": kind}
	var project domain.Project
	err := r.coll.FindOne(ctx, filter).Decode(&project)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	r.cleanEnv(&project)
	return &project, nil
}

// GetEnv returns only env information for a project.
func (r *ProjectRepository) GetEnv(ctx context.Context, id int64) ([]domain.ProjectEnv, error) {
	filter := bson.M{"_id": id}
	opts := options.FindOne().SetProjection(bson.M{"env": 1})
	var project domain.Project
	err := r.coll.FindOne(ctx, filter, opts).Decode(&project)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	r.cleanEnv(&project)
	return project.Env, nil
}

// CountAuthorizedProjects returns the number of projects a user can access in a group.
func (r *ProjectRepository) CountAuthorizedProjects(ctx context.Context, groupID, uid int64) (int64, error) {
	filter := bson.M{"group_id": groupID, "members.uid": uid}
	return r.coll.CountDocuments(ctx, filter)
}

// GetBaseInfo returns a subset of project fields.
func (r *ProjectRepository) GetBaseInfo(ctx context.Context, id int64, projection bson.M) (*domain.Project, error) {
	filter := bson.M{"_id": id}
	opts := options.FindOne()
	if len(projection) > 0 {
		opts.SetProjection(projection)
	}
	var project domain.Project
	err := r.coll.FindOne(ctx, filter, opts).Decode(&project)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	r.cleanEnv(&project)
	return &project, nil
}

// FindByDomain returns projects by production domain.
func (r *ProjectRepository) FindByDomain(ctx context.Context, host string) ([]domain.Project, error) {
	cursor, err := r.coll.Find(ctx, bson.M{"prd_host": host})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var projects []domain.Project
	if err := cursor.All(ctx, &projects); err != nil {
		return nil, err
	}
	for i := range projects {
		r.cleanEnv(&projects[i])
	}
	return projects, nil
}

// CountByName returns number of projects with same name under a group.
func (r *ProjectRepository) CountByName(ctx context.Context, name string, groupID int64) (int64, error) {
	filter := bson.M{"name": name, "group_id": groupID}
	return r.coll.CountDocuments(ctx, filter)
}

// CountByDomain returns number of projects with same domain/basepath.
func (r *ProjectRepository) CountByDomain(ctx context.Context, domain, basePath string) (int64, error) {
	filter := bson.M{"prd_host": domain, "basepath": basePath}
	return r.coll.CountDocuments(ctx, filter)
}

// ListByGroup returns projects in a group ordered by creation.
func (r *ProjectRepository) ListByGroup(ctx context.Context, groupID int64) ([]domain.Project, error) {
	cursor, err := r.coll.Find(ctx, bson.M{"group_id": groupID}, options.Find().
		SetSort(bson.D{{Key: "_id", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var projects []domain.Project
	if err := cursor.All(ctx, &projects); err != nil {
		return nil, err
	}
	for i := range projects {
		r.cleanEnv(&projects[i])
	}
	return projects, nil
}

// CountAll returns total project count.
func (r *ProjectRepository) CountAll(ctx context.Context) (int64, error) {
	return r.coll.CountDocuments(ctx, bson.M{})
}

// CountPublic returns number of public projects in a group.
func (r *ProjectRepository) CountPublic(ctx context.Context, groupID int64) (int64, error) {
	filter := bson.M{"group_id": groupID, "project_type": "public"}
	return r.coll.CountDocuments(ctx, filter)
}

// ListByGroupWithPaging returns paginated projects for a group.
func (r *ProjectRepository) ListByGroupWithPaging(ctx context.Context, groupID, page, limit int64) ([]domain.Project, error) {
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}
	filter := bson.M{"group_id": groupID}
	cursor, err := r.coll.Find(ctx, filter, options.Find().
		SetSort(bson.D{{Key: "_id", Value: -1}}).
		SetSkip((page-1)*limit).
		SetLimit(limit))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var projects []domain.Project
	if err := cursor.All(ctx, &projects); err != nil {
		return nil, err
	}
	for i := range projects {
		r.cleanEnv(&projects[i])
	}
	return projects, nil
}

// CountByGroup returns number of projects within a group.
func (r *ProjectRepository) CountByGroup(ctx context.Context, groupID int64) (int64, error) {
	filter := bson.M{"group_id": groupID}
	return r.coll.CountDocuments(ctx, filter)
}

// SoftDelete removes a project.
func (r *ProjectRepository) SoftDelete(ctx context.Context, id int64) error {
	_, err := r.coll.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

// SoftDeleteByGroup removes projects under a group.
func (r *ProjectRepository) SoftDeleteByGroup(ctx context.Context, groupID int64) error {
	_, err := r.coll.DeleteMany(ctx, bson.M{"group_id": groupID})
	return err
}

// Update modifies project metadata and refreshes update time.
func (r *ProjectRepository) Update(ctx context.Context, id int64, updates bson.M) error {
	if len(updates) == 0 {
		return nil
	}
	updates["up_time"] = time.Now().Unix()
	update := bson.M{"$set": updates}
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": id}, update)
	return err
}

// AddMembers appends members to a project.
func (r *ProjectRepository) AddMembers(ctx context.Context, projectID int64, members []domain.ProjectMember) error {
	if len(members) == 0 {
		return nil
	}
	docs := make([]interface{}, len(members))
	for i := range members {
		docs[i] = members[i]
	}
	update := bson.M{"$push": bson.M{"members": bson.M{"$each": docs}}}
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": projectID}, update)
	return err
}

// RemoveMember removes a member from project.
func (r *ProjectRepository) RemoveMember(ctx context.Context, projectID, uid int64) error {
	update := bson.M{"$pull": bson.M{"members": bson.M{"uid": uid}}}
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": projectID}, update)
	return err
}

// CountMemberOccurrences checks membership duplication.
func (r *ProjectRepository) CountMemberOccurrences(ctx context.Context, projectID, uid int64) (int64, error) {
	filter := bson.M{"_id": projectID, "members.uid": uid}
	return r.coll.CountDocuments(ctx, filter)
}

// ChangeMemberRole updates role for a specific member.
func (r *ProjectRepository) ChangeMemberRole(ctx context.Context, projectID, uid int64, role string) error {
	update := bson.M{"$set": bson.M{"members.$[member].role": role}}
	opts := options.Update().SetArrayFilters(options.ArrayFilters{Filters: []interface{}{bson.M{"member.uid": uid}}})
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": projectID, "members.uid": uid}, update, opts)
	return err
}

// ChangeMemberEmailNotice updates email notification flag for a member.
func (r *ProjectRepository) ChangeMemberEmailNotice(ctx context.Context, projectID, uid int64, notice bool) error {
	update := bson.M{"$set": bson.M{"members.$[member].email_notice": notice}}
	opts := options.Update().SetArrayFilters(options.ArrayFilters{Filters: []interface{}{bson.M{"member.uid": uid}}})
	_, err := r.coll.UpdateOne(ctx, bson.M{"_id": projectID, "members.uid": uid}, update, opts)
	return err
}

// Search performs fuzzy lookup by project name.
func (r *ProjectRepository) Search(ctx context.Context, keyword string, limit int64) ([]domain.Project, error) {
	if limit <= 0 {
		limit = 10
	}
	regex := bson.M{"$regex": keyword, "$options": "i"}
	cursor, err := r.coll.Find(ctx, bson.M{"name": regex}, options.Find().SetLimit(limit))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var projects []domain.Project
	if err := cursor.All(ctx, &projects); err != nil {
		return nil, err
	}
	for i := range projects {
		r.cleanEnv(&projects[i])
	}
	return projects, nil
}

// GetAuthorizedProjects returns accessible project ids for a user.
func (r *ProjectRepository) GetAuthorizedProjects(ctx context.Context, uid int64) ([]domain.Project, error) {
	filter := bson.M{"$or": []bson.M{
		{"members.uid": uid, "project_type": "private"},
		{"uid": uid, "project_type": "private"},
		{"project_type": "public"},
	}}
	cursor, err := r.coll.Find(ctx, filter, options.Find().SetProjection(bson.M{"group_id": 1}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var projects []domain.Project
	if err := cursor.All(ctx, &projects); err != nil {
		return nil, err
	}
	return projects, nil
}

func (r *ProjectRepository) cleanEnv(project *domain.Project) {
	for i := range project.Env {
		env := &project.Env[i]
		if len(env.Global) == 0 {
			continue
		}
		filtered := make([]domain.ProjectEnvGlobal, 0, len(env.Global))
		for _, g := range env.Global {
			if g.Name == "" && g.Value == "" {
				continue
			}
			filtered = append(filtered, g)
		}
		env.Global = filtered
	}
}
