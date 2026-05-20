package importer

import (
	"context"
	"testing"

	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

type fakeCategoryStore struct {
	nextID int64
	cats   []domain.InterfaceCategory
}

func (s *fakeCategoryStore) ListByProject(ctx context.Context, projectID int64) ([]domain.InterfaceCategory, error) {
	return s.cats, nil
}

func (s *fakeCategoryStore) Create(ctx context.Context, cat *domain.InterfaceCategory) error {
	if cat.ID == 0 {
		s.nextID++
		cat.ID = s.nextID
	}
	s.cats = append(s.cats, *cat)
	return nil
}

type fakeInterfaceStore struct {
	items   []domain.Interface
	updates []bson.M
}

func (s *fakeInterfaceStore) FindByPath(ctx context.Context, projectID int64, path, method string, projection bson.M) ([]domain.Interface, error) {
	for _, item := range s.items {
		if item.ProjectID == projectID && item.Path == path && item.Method == method {
			return []domain.Interface{item}, nil
		}
	}
	return nil, nil
}

func (s *fakeInterfaceStore) Create(ctx context.Context, iface *domain.Interface) error {
	iface.ID = int64(len(s.items) + 1)
	s.items = append(s.items, *iface)
	return nil
}

func (s *fakeInterfaceStore) Update(ctx context.Context, id int64, updateFields bson.M) error {
	s.updates = append(s.updates, updateFields)
	return nil
}

func TestImportYapiJSONCreatesCategoriesAndInterfaces(t *testing.T) {
	cats := &fakeCategoryStore{nextID: 10}
	interfaces := &fakeInterfaceStore{}
	service := NewService(cats, interfaces)

	result, err := service.Import(context.Background(), Input{
		ProjectID: 1,
		Type:      "json",
		Merge:     "normal",
		UID:       999999,
		Content: `[{
			"name":"cat-a",
			"desc":"category",
			"list":[{
				"title":"ping",
				"path":"/ping",
				"method":"GET",
				"desc":"ping desc",
				"req_query":[{"name":"q","required":"1","desc":"query"}],
				"res_body_type":"json",
				"res_body":"{\"ok\":true}"
			}]
		}]`,
	})
	if err != nil {
		t.Fatalf("import yapi json: %v", err)
	}
	if result.Created != 1 || len(cats.cats) != 1 || len(interfaces.items) != 1 {
		t.Fatalf("unexpected import result=%#v cats=%#v interfaces=%#v", result, cats.cats, interfaces.items)
	}
	got := interfaces.items[0]
	if got.CatID != cats.cats[0].ID || got.Title != "ping" || got.Path != "/ping" || got.Method != "GET" || len(got.ReqQuery) != 1 {
		t.Fatalf("imported interface mismatch: %#v", got)
	}
}

func TestImportSwaggerCreatesInterfaceWithBodyAndResponseSchema(t *testing.T) {
	cats := &fakeCategoryStore{nextID: 20}
	interfaces := &fakeInterfaceStore{}
	service := NewService(cats, interfaces)

	result, err := service.Import(context.Background(), Input{
		ProjectID: 1,
		Type:      "swagger",
		Merge:     "normal",
		UID:       999999,
		Content: `{
			"swagger":"2.0",
			"basePath":"/api",
			"paths":{
				"/items":{
					"post":{
						"tags":["items"],
						"summary":"create item",
						"parameters":[
							{"name":"root","in":"body","schema":{"type":"object","properties":{"name":{"type":"string"}}}},
							{"name":"token","in":"header","required":true,"description":"auth","type":"string"}
						],
						"responses":{"200":{"schema":{"type":"object","properties":{"ok":{"type":"boolean"}}}}}
					}
				}
			}
		}`,
	})
	if err != nil {
		t.Fatalf("import swagger: %v", err)
	}
	if result.Created != 1 || len(interfaces.items) != 1 {
		t.Fatalf("unexpected import result=%#v interfaces=%#v", result, interfaces.items)
	}
	got := interfaces.items[0]
	if got.Path != "/items" || got.Method != "POST" || got.ReqBodyType != "json" || !got.ReqBodyIsJSONSchema || !got.ResBodyIsJSONSchema {
		t.Fatalf("swagger import mismatch: %#v", got)
	}
	if len(got.ReqHeaders) != 1 || got.ReqHeaders[0].Name != "token" {
		t.Fatalf("missing header import: %#v", got.ReqHeaders)
	}
}

func TestImportUpdatesExistingInterface(t *testing.T) {
	cats := &fakeCategoryStore{nextID: 10, cats: []domain.InterfaceCategory{{ID: 1, ProjectID: 1, Name: "默认分类"}}}
	interfaces := &fakeInterfaceStore{items: []domain.Interface{{ID: 9, ProjectID: 1, CatID: 1, Title: "old", Path: "/ping", Method: "GET"}}}
	service := NewService(cats, interfaces)

	result, err := service.Import(context.Background(), Input{
		ProjectID: 1,
		Type:      "json",
		Merge:     "merge",
		UID:       999999,
		Content:   `[{"name":"默认分类","list":[{"title":"new","path":"/ping","method":"GET"}]}]`,
	})
	if err != nil {
		t.Fatalf("import existing: %v", err)
	}
	if result.Updated != 1 || len(interfaces.updates) != 1 {
		t.Fatalf("expected one update, got result=%#v updates=%#v", result, interfaces.updates)
	}
	if interfaces.updates[0]["title"] != "new" {
		t.Fatalf("expected title update, got %#v", interfaces.updates[0])
	}
}
