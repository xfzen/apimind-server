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

func (s *fakeStores) FindByGroupAndName(_ context.Context, groupID int64, name string) (*domain.Project, error) {
	for i := range s.projects {
		if s.projects[i].GroupID == groupID && s.projects[i].Name == name {
			return &s.projects[i], nil
		}
	}
	return nil, nil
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

func (s *fakeStores) FindByTemplateKey(_ context.Context, projectID int64, key string) (*domain.Interface, error) {
	for i := range s.interfaces {
		if s.interfaces[i].ProjectID == projectID && s.interfaces[i].TemplateKey == key {
			return &s.interfaces[i], nil
		}
	}
	return nil, nil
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
