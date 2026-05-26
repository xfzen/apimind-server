package template

import (
	"context"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/bson"

	"apimind/internal/domain"
)

func TestServiceGetTemplateReturnsMarkdownDocument(t *testing.T) {
	stores := newFakeStores()
	stores.projects = append(stores.projects, domain.Project{ID: 10, Name: "_templates", GroupID: 1, Kind: "template", ProjectType: "private"})
	stores.categories = append(stores.categories, domain.InterfaceCategory{ID: 20, ProjectID: 10, Name: "API"})
	stores.interfaces = append(stores.interfaces, domain.Interface{
		ID: 100, ProjectID: 10, CatID: 20, Title: "API Integration Spec Template",
		AssetType: "doc_template", TemplateKey: "api-integration-spec", Markdown: "# API",
	})
	svc := NewService(Deps{Groups: stores, Projects: stores, Categories: stores, Interfaces: stores, Users: stores})

	got, err := svc.Get(context.Background(), GetInput{Key: "api-integration-spec"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Key != "api-integration-spec" || got.Markdown != "# API" || got.Category != "API" {
		t.Fatalf("unexpected template: %+v", got)
	}
}

func TestServiceUpdateTemplateRequiresAdminAndChangeMeta(t *testing.T) {
	stores := newFakeStores()
	stores.users[1] = domain.User{ID: 1, Role: "dev"}
	svc := NewService(Deps{Users: stores})

	_, err := svc.Update(context.Background(), UpdateInput{
		ActorUID: 1,
		Key:      "api-integration-spec",
		Markdown: "# API",
	})
	if err == nil || !strings.Contains(err.Error(), "admin") {
		t.Fatalf("expected admin error, got %v", err)
	}
}

func TestServiceUpdateTemplateRejectsHTTPInterfaceFields(t *testing.T) {
	stores := newFakeStores()
	stores.users[1] = domain.User{ID: 1, Role: "admin"}
	svc := NewService(Deps{Users: stores})

	_, err := svc.Update(context.Background(), UpdateInput{
		ActorUID:        1,
		Key:             "api-integration-spec",
		Markdown:        "# API",
		ChangeReason:    "standard update",
		ChangeSummary:   "refresh wording",
		ForbiddenFields: []string{"method"},
	})
	if err == nil || !strings.Contains(err.Error(), "template document") {
		t.Fatalf("expected forbidden field error, got %v", err)
	}
}

type fakeStores struct {
	groups     []domain.Group
	projects   []domain.Project
	categories []domain.InterfaceCategory
	interfaces []domain.Interface
	users      map[int64]domain.User
	updates    map[int64]bson.M
}

func newFakeStores() *fakeStores {
	return &fakeStores{
		groups: []domain.Group{{
			ID:   1,
			Name: "_system",
			Type: "private",
		}},
		users:   map[int64]domain.User{},
		updates: map[int64]bson.M{},
	}
}

func (s *fakeStores) FindByName(_ context.Context, name string) (*domain.Group, error) {
	for i := range s.groups {
		if s.groups[i].Name == name {
			return &s.groups[i], nil
		}
	}
	return nil, nil
}

func (s *fakeStores) Create(_ context.Context, group *domain.Group) error {
	if group.ID == 0 {
		group.ID = int64(len(s.groups) + 1)
	}
	s.groups = append(s.groups, *group)
	return nil
}

func (s *fakeStores) FindByGroupAndName(_ context.Context, groupID int64, name string) (*domain.Project, error) {
	for i := range s.projects {
		if s.projects[i].GroupID == groupID && s.projects[i].Name == name {
			return &s.projects[i], nil
		}
	}
	return nil, nil
}

func (s *fakeStores) createProject(project *domain.Project) {
	if project.ID == 0 {
		project.ID = int64(len(s.projects) + 10)
	}
	s.projects = append(s.projects, *project)
}

func (s *fakeStores) Get(_ context.Context, id int64) (*domain.InterfaceCategory, error) {
	for i := range s.categories {
		if s.categories[i].ID == id {
			return &s.categories[i], nil
		}
	}
	return nil, nil
}

func (s *fakeStores) ListByProject(_ context.Context, projectID int64) ([]domain.InterfaceCategory, error) {
	var out []domain.InterfaceCategory
	for _, cat := range s.categories {
		if cat.ProjectID == projectID {
			out = append(out, cat)
		}
	}
	return out, nil
}

func (s *fakeStores) FindByProjectAndName(_ context.Context, projectID int64, name string) (*domain.InterfaceCategory, error) {
	for i := range s.categories {
		if s.categories[i].ProjectID == projectID && s.categories[i].Name == name {
			return &s.categories[i], nil
		}
	}
	return nil, nil
}

func (s *fakeStores) createCategory(cat *domain.InterfaceCategory) {
	if cat.ID == 0 {
		cat.ID = int64(len(s.categories) + 20)
	}
	s.categories = append(s.categories, *cat)
}

func (s *fakeStores) FindByTemplateKey(_ context.Context, projectID int64, key string) (*domain.Interface, error) {
	for i := range s.interfaces {
		if s.interfaces[i].ProjectID == projectID && s.interfaces[i].TemplateKey == key {
			return &s.interfaces[i], nil
		}
	}
	return nil, nil
}

func (s *fakeStores) createInterface(iface *domain.Interface) {
	if iface.ID == 0 {
		iface.ID = int64(len(s.interfaces) + 100)
	}
	s.interfaces = append(s.interfaces, *iface)
}

func (s *fakeStores) ListTemplates(_ context.Context, projectID int64, assetType, keyword string, limit int64) ([]domain.Interface, error) {
	var out []domain.Interface
	for _, iface := range s.interfaces {
		if iface.ProjectID != projectID || iface.AssetType == "" {
			continue
		}
		if assetType != "" && iface.AssetType != assetType {
			continue
		}
		if keyword != "" && !strings.Contains(strings.ToLower(iface.Title+" "+iface.TemplateKey+" "+iface.Desc), strings.ToLower(keyword)) {
			continue
		}
		out = append(out, iface)
		if limit > 0 && int64(len(out)) >= limit {
			break
		}
	}
	return out, nil
}

func (s *fakeStores) Update(_ context.Context, id int64, updateFields bson.M) error {
	s.updates[id] = updateFields
	for i := range s.groups {
		if s.groups[i].ID == id {
			if typ, ok := updateFields["type"].(string); ok {
				s.groups[i].Type = typ
			}
			if hidden, ok := updateFields["hidden"].(bool); ok {
				s.groups[i].Hidden = hidden
			}
		}
	}
	for i := range s.projects {
		if s.projects[i].ID == id {
			if kind, ok := updateFields["kind"].(string); ok {
				s.projects[i].Kind = kind
			}
			if projectType, ok := updateFields["project_type"].(string); ok {
				s.projects[i].ProjectType = projectType
			}
		}
	}
	for i := range s.interfaces {
		if s.interfaces[i].ID == id {
			if markdown, ok := updateFields["markdown"].(string); ok {
				s.interfaces[i].Markdown = markdown
			}
			if title, ok := updateFields["title"].(string); ok {
				s.interfaces[i].Title = title
			}
			if desc, ok := updateFields["desc"].(string); ok {
				s.interfaces[i].Desc = desc
			}
			if assetType, ok := updateFields["asset_type"].(string); ok {
				s.interfaces[i].AssetType = assetType
			}
			if seedHash, ok := updateFields["template_seed_hash"].(string); ok {
				s.interfaces[i].TemplateSeedHash = seedHash
			}
			if source, ok := updateFields["source"].(string); ok {
				s.interfaces[i].Source = source
			}
			if catID, ok := updateFields["catid"].(int64); ok {
				s.interfaces[i].CatID = catID
			}
		}
	}
	return nil
}

func (s *fakeStores) FindByID(_ context.Context, id int64) (*domain.User, error) {
	user, ok := s.users[id]
	if !ok {
		return nil, nil
	}
	return &user, nil
}

func (s *fakeStores) countGroupsByName(name string) int {
	count := 0
	for _, group := range s.groups {
		if group.Name == name {
			count++
		}
	}
	return count
}

func (s *fakeStores) countProjectsByName(name string) int {
	count := 0
	for _, project := range s.projects {
		if project.Name == name {
			count++
		}
	}
	return count
}

func (s *fakeStores) countTemplates() int {
	count := 0
	for _, iface := range s.interfaces {
		if iface.TemplateKey != "" {
			count++
		}
	}
	return count
}

func (s *fakeStores) countTemplateByKey(key string) int {
	count := 0
	for _, iface := range s.interfaces {
		if iface.TemplateKey == key {
			count++
		}
	}
	return count
}

func (s *fakeStores) manualEditTemplate(key, markdown string) {
	for i := range s.interfaces {
		if s.interfaces[i].TemplateKey == key {
			s.interfaces[i].Markdown = markdown
			return
		}
	}
}

func (s *fakeStores) templateMarkdown(key string) string {
	for _, iface := range s.interfaces {
		if iface.TemplateKey == key {
			return iface.Markdown
		}
	}
	return ""
}

type fakeBootstrapGroups struct{ *fakeStores }

func (s fakeBootstrapGroups) Create(ctx context.Context, group *domain.Group) error {
	return s.fakeStores.Create(ctx, group)
}

func (s fakeBootstrapGroups) Update(ctx context.Context, id int64, updates bson.M) error {
	return s.fakeStores.Update(ctx, id, updates)
}

type fakeBootstrapProjects struct{ *fakeStores }

func (s fakeBootstrapProjects) Create(_ context.Context, project *domain.Project) error {
	s.createProject(project)
	return nil
}

func (s fakeBootstrapProjects) Update(ctx context.Context, id int64, updates bson.M) error {
	return s.fakeStores.Update(ctx, id, updates)
}

type fakeBootstrapCategories struct{ *fakeStores }

func (s fakeBootstrapCategories) Create(_ context.Context, cat *domain.InterfaceCategory) error {
	s.createCategory(cat)
	return nil
}

type fakeBootstrapInterfaces struct{ *fakeStores }

func (s fakeBootstrapInterfaces) Create(_ context.Context, iface *domain.Interface) error {
	s.createInterface(iface)
	return nil
}

func (s fakeBootstrapInterfaces) Update(ctx context.Context, id int64, updateFields bson.M) error {
	return s.fakeStores.Update(ctx, id, updateFields)
}
