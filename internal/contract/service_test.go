package contract

import (
	"context"
	"strings"
	"testing"

	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

func TestServiceListSpacesReadOnly(t *testing.T) {
	svc, _ := newServiceWithObservableFakes()
	got, err := svc.ListSpaces(context.Background(), RequestContext{}, ListSpacesInput{Keyword: "core"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 || got.Items[0].Name != "core" {
		t.Fatalf("unexpected spaces: %+v", got.Items)
	}
}

func TestServiceListSpacesIgnoresTokenSpaceScope(t *testing.T) {
	svc, _ := newServiceWithObservableFakes()
	rc := RequestContext{Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}, SpaceIDs: map[int64]struct{}{1: {}}}}
	got, err := svc.ListSpaces(context.Background(), rc, ListSpacesInput{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 2 {
		t.Fatalf("workspace discovery should ignore token space scope, got %+v", got.Items)
	}
}

func TestServiceListProjectsIgnoresTokenProjectScopeForDiscovery(t *testing.T) {
	svc, _ := newServiceWithObservableFakes()
	rc := RequestContext{Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
	got, err := svc.ListProjects(context.Background(), rc, ListProjectsInput{SpaceID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 2 {
		t.Fatalf("unexpected projects: %+v", got.Items)
	}
}

func TestServiceSearchInterfacesDoesNotUseTokenProjectScope(t *testing.T) {
	svc, _ := newServiceWithObservableFakes()
	rc := RequestContext{Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
	got, err := svc.SearchInterfaces(context.Background(), rc, SearchInterfacesInput{ProjectID: 202, Keyword: "billing"})
	if err != nil {
		t.Fatalf("project content read should not be limited by token project scope: %v", err)
	}
	if len(got.Items) != 1 || got.Items[0].ProjectID != 202 {
		t.Fatalf("unexpected interfaces: %+v", got.Items)
	}
}

func TestServiceUpsertGroupCreatesAndAudits(t *testing.T) {
	svc, stores := newServiceWithObservableFakes()
	rc := RequestContext{Actor: Actor{UID: 7, Username: "codex", Source: SourceCodex}, Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
	meta := ChangeMeta{Source: SourceAIAgent, AgentProvider: "codex", ChangeReason: "new resource", ChangeSummary: "add order group"}

	got, err := svc.UpsertGroup(context.Background(), rc, UpsertGroupInput{ProjectID: 101, Name: "Orders"}, meta)
	if err != nil {
		t.Fatal(err)
	}
	if got.Action != "create" {
		t.Fatalf("expected create, got %s", got.Action)
	}
	created := stores.Categories.Created[0]
	if created.Source != "ai_agent" || created.AgentProvider != "codex" || created.LastChangeReason != "new resource" || created.LastChangeSummary != "add order group" || created.LastChangedBy != int64(7) {
		t.Fatalf("category change metadata not persisted: %+v", created)
	}
	if len(stores.Logs.Created) != 1 {
		t.Fatalf("expected one audit log")
	}
}

func TestServiceUpsertInterfaceUpdatesByPathMethod(t *testing.T) {
	svc, stores := newServiceWithObservableFakes()
	stores.Interfaces.Items = append(stores.Interfaces.Items, domain.Interface{ID: 33, ProjectID: 101, Path: "/orders", Method: "GET", Title: "Old"})
	rc := RequestContext{Actor: Actor{UID: 7, Username: "codex", Source: SourceCodex}, Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
	meta := ChangeMeta{Source: SourceAIAgent, AgentProvider: "codex", ChangeReason: "sync implementation", ChangeSummary: "update response schema"}

	got, err := svc.UpsertInterface(context.Background(), rc, UpsertInterfaceInput{
		CreateInterfaceInput: CreateInterfaceInput{ProjectID: 101, Path: "/orders", Method: "GET", Title: "List orders"},
	}, meta)
	if err != nil {
		t.Fatal(err)
	}
	if got.Action != "update" || got.Interface.ID != 33 {
		t.Fatalf("unexpected result: %+v", got)
	}
	if stores.Interfaces.Updated[33]["edit_uid"] != int64(7) {
		t.Fatalf("edit_uid not set")
	}
	if stores.Interfaces.Updated[33]["source"] != "ai_agent" || stores.Interfaces.Updated[33]["agent_provider"] != "codex" || stores.Interfaces.Updated[33]["last_change_reason"] != "sync implementation" || stores.Interfaces.Updated[33]["last_change_summary"] != "update response schema" || stores.Interfaces.Updated[33]["last_changed_by"] != int64(7) {
		t.Fatalf("interface change metadata not persisted: %#v", stores.Interfaces.Updated[33])
	}
}

func TestServiceUpsertInterfacePersistsStructuredSchema(t *testing.T) {
	svc, stores := newServiceWithObservableFakes()
	rc := RequestContext{Actor: Actor{UID: 7, Username: "codex", Source: SourceCodex}, Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
	meta := ChangeMeta{Source: SourceAIAgent, AgentProvider: "codex", ChangeReason: "sync schema", ChangeSummary: "write structured schemas"}

	got, err := svc.UpsertInterface(context.Background(), rc, UpsertInterfaceInput{
		CreateInterfaceInput: CreateInterfaceInput{
			ProjectID:   101,
			GroupID:     11,
			Title:       "Create order",
			Path:        "/orders",
			Method:      "POST",
			Description: "Create an order",
			RequestSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"name": map[string]any{"type": "string"},
				},
			},
			ResponseSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ok": map[string]any{"type": "boolean"},
				},
			},
		},
	}, meta)
	if err != nil {
		t.Fatal(err)
	}
	if got.Action != "create" {
		t.Fatalf("action=%s", got.Action)
	}
	if got.RequestSchemaStatus != SchemaStatusValid || got.ResponseSchemaStatus != SchemaStatusValid {
		t.Fatalf("schema status not returned: %+v", got)
	}
	created := stores.Interfaces.Created[0]
	if created.Desc != "Create an order" {
		t.Fatalf("description not mapped to desc: %+v", created)
	}
	if created.ReqBodyType != "json" || !created.ReqBodyIsJSONSchema || created.ReqBodyOther == "" {
		t.Fatalf("request schema not persisted: %+v", created)
	}
	if created.ResBodyType != "json" || !created.ResBodyIsJSONSchema || created.ResBody == "" {
		t.Fatalf("response schema not persisted: %+v", created)
	}
}

func TestServiceUpsertInterfaceRejectsExampleInSchemaField(t *testing.T) {
	svc, stores := newServiceWithObservableFakes()
	rc := RequestContext{Actor: Actor{UID: 7, Username: "codex", Source: SourceCodex}, Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
	meta := ChangeMeta{Source: SourceAIAgent, AgentProvider: "codex", ChangeReason: "sync schema", ChangeSummary: "reject bad schema"}

	_, err := svc.UpsertInterface(context.Background(), rc, UpsertInterfaceInput{
		CreateInterfaceInput: CreateInterfaceInput{
			ProjectID: 101,
			GroupID:   11,
			Title:     "Create order",
			Path:      "/orders",
			Method:    "POST",
			RequestSchema: map[string]any{
				"name": "张三",
				"age":  float64(18),
			},
		},
	}, meta)
	if err == nil {
		t.Fatalf("expected invalid schema error")
	}
	if len(stores.Interfaces.Created) != 0 {
		t.Fatalf("invalid schema should not create interface: %+v", stores.Interfaces.Created)
	}
}

func TestServiceUpsertInterfaceInfersSchemaFromExample(t *testing.T) {
	svc, stores := newServiceWithObservableFakes()
	rc := RequestContext{Actor: Actor{UID: 7, Username: "codex", Source: SourceCodex}, Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
	meta := ChangeMeta{Source: SourceAIAgent, AgentProvider: "codex", ChangeReason: "sync schema", ChangeSummary: "infer schema from example"}

	got, err := svc.UpsertInterface(context.Background(), rc, UpsertInterfaceInput{
		CreateInterfaceInput: CreateInterfaceInput{
			ProjectID:      101,
			GroupID:        11,
			Title:          "Create order",
			Path:           "/orders",
			Method:         "POST",
			RequestExample: map[string]any{"name": "张三", "age": float64(18)},
		},
	}, meta)
	if err != nil {
		t.Fatal(err)
	}
	if got.RequestSchemaStatus != SchemaStatusInferredFromExample {
		t.Fatalf("request schema status=%q", got.RequestSchemaStatus)
	}
	created := stores.Interfaces.Created[0]
	if !created.ReqBodyIsJSONSchema || created.ReqBodyType != "json" {
		t.Fatalf("inferred request schema not marked as json schema: %+v", created)
	}
}

func TestServiceUpsertInterfaceDoesNotClearSchemaWhenSchemaAbsent(t *testing.T) {
	svc, stores := newServiceWithObservableFakes()
	stores.Interfaces.Items = append(stores.Interfaces.Items, domain.Interface{
		ID:                  33,
		ProjectID:           101,
		CatID:               11,
		Title:               "Existing order",
		Path:                "/orders",
		Method:              "POST",
		ReqBodyType:         "json",
		ReqBodyOther:        `{"type":"object"}`,
		ReqBodyIsJSONSchema: true,
		ResBodyType:         "json",
		ResBody:             `{"type":"object"}`,
		ResBodyIsJSONSchema: true,
	})
	rc := RequestContext{Actor: Actor{UID: 7, Username: "codex", Source: SourceCodex}, Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
	meta := ChangeMeta{Source: SourceAIAgent, AgentProvider: "codex", ChangeReason: "sync schema", ChangeSummary: "metadata update only"}

	_, err := svc.UpsertInterface(context.Background(), rc, UpsertInterfaceInput{
		ID: 33,
		CreateInterfaceInput: CreateInterfaceInput{
			GroupID: 11,
			Title:   "Existing order updated",
			Path:    "/orders",
			Method:  "POST",
		},
	}, meta)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := stores.Interfaces.Updated[33]["req_body_is_json_schema"]; ok {
		t.Fatalf("request schema flag should not be updated when schema is absent: %#v", stores.Interfaces.Updated[33])
	}
	if _, ok := stores.Interfaces.Updated[33]["res_body_is_json_schema"]; ok {
		t.Fatalf("response schema flag should not be updated when schema is absent: %#v", stores.Interfaces.Updated[33])
	}
}

func TestServiceUpsertInterfacesBatchPartialSuccess(t *testing.T) {
	svc, stores := newServiceWithObservableFakes()
	rc := RequestContext{Actor: Actor{UID: 7, Username: "codex", Source: SourceCodex}, Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
	meta := ChangeMeta{Source: SourceAIAgent, AgentProvider: "codex", ChangeReason: "batch sync", ChangeSummary: "sync two interfaces"}

	got, err := svc.UpsertInterfacesBatch(context.Background(), rc, UpsertInterfacesBatchInput{
		ProjectID: 101,
		GroupID:   11,
		Items: []BatchInterfaceInput{
			{
				Title:  "Create order",
				Path:   "/orders/",
				Method: "post",
				RequestSchema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"name": map[string]any{"type": "string"},
					},
				},
			},
			{
				Title:  "Bad schema",
				Path:   "/bad",
				Method: "POST",
				RequestSchema: map[string]any{
					"name": "not schema",
				},
			},
		},
	}, meta)
	if err != nil {
		t.Fatal(err)
	}
	if got.Created != 1 || got.Updated != 0 || got.Failed != 1 || len(got.Items) != 2 {
		t.Fatalf("unexpected batch result: %+v", got)
	}
	if got.Items[0].Operation != "created" || got.Items[0].Path != "/orders" || got.Items[0].Method != "POST" {
		t.Fatalf("first item not normalized/created: %+v", got.Items[0])
	}
	if got.Items[1].Operation != "failed" || got.Items[1].Error == "" {
		t.Fatalf("second item should fail with error: %+v", got.Items[1])
	}
	if len(stores.Interfaces.Created) != 1 {
		t.Fatalf("expected one created interface: %+v", stores.Interfaces.Created)
	}
}

func TestServiceUpsertInterfacesBatchMovesExistingInterfaceToTargetCat(t *testing.T) {
	svc, stores := newServiceWithObservableFakes()
	stores.Categories.Items = append(stores.Categories.Items, domain.InterfaceCategory{ID: 12, ProjectID: 101, Name: "Target"})
	stores.Interfaces.Items = append(stores.Interfaces.Items, domain.Interface{
		ID:        33,
		ProjectID: 101,
		CatID:     11,
		Path:      "/orders",
		Method:    "GET",
		Title:     "Old order",
	})
	rc := RequestContext{Actor: Actor{UID: 7, Username: "codex", Source: SourceCodex}, Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
	meta := ChangeMeta{Source: SourceAIAgent, AgentProvider: "codex", ChangeReason: "batch sync", ChangeSummary: "move existing interface"}

	got, err := svc.UpsertInterfacesBatch(context.Background(), rc, UpsertInterfacesBatchInput{
		ProjectID: 101,
		GroupID:   12,
		Items: []BatchInterfaceInput{{
			Title:  "List orders",
			Path:   "/orders/",
			Method: "get",
			ResponseSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"total": map[string]any{"type": "integer"},
				},
			},
		}},
	}, meta)
	if err != nil {
		t.Fatal(err)
	}
	if got.Updated != 1 || got.Items[0].InterfaceID != 33 || !got.Items[0].CatMoved || got.Items[0].PreviousCat != "Default" {
		t.Fatalf("expected moved update: %+v", got)
	}
	if stores.Interfaces.Updated[33]["catid"] != int64(12) {
		t.Fatalf("catid not moved: %#v", stores.Interfaces.Updated[33])
	}
}

func TestServiceCreateInterfaceRejectsMissingChangeSummary(t *testing.T) {
	svc, _ := newServiceWithObservableFakes()
	rc := RequestContext{Actor: Actor{UID: 7, Username: "codex", Source: SourceCodex}, Scope: Scope{ProjectIDs: map[int64]struct{}{101: {}}}}
	_, err := svc.CreateInterface(context.Background(), rc, CreateInterfaceInput{ProjectID: 101, Title: "x", Path: "/x", Method: "GET"}, ChangeMeta{Source: SourceAIAgent, AgentProvider: "codex", ChangeReason: "reason"})
	if err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestContractWritesRejectTemplateProject(t *testing.T) {
	svc, stores := newServiceWithObservableFakes()
	stores.Groups.Items = append(stores.Groups.Items, domain.Group{ID: 9, Name: "_system", Type: "system", Hidden: true})
	stores.Projects.Items = append(stores.Projects.Items, domain.Project{ID: 909, Name: "_templates", GroupID: 9, Kind: "template"})
	stores.Categories.Items = append(stores.Categories.Items, domain.InterfaceCategory{ID: 90, ProjectID: 909, Name: "API"})
	stores.Interfaces.Items = append(stores.Interfaces.Items, domain.Interface{ID: 900, ProjectID: 909, CatID: 90, Title: "Template", Path: "/template", Method: "GET"})
	rc := RequestContext{Actor: Actor{UID: 7, Username: "codex", Source: SourceCodex}}
	meta := ChangeMeta{Source: SourceAIAgent, AgentProvider: "codex", ChangeReason: "test", ChangeSummary: "test"}

	cases := []struct {
		name string
		run  func() error
	}{
		{
			name: "create group",
			run: func() error {
				_, err := svc.CreateGroup(context.Background(), rc, CreateGroupInput{ProjectID: 909, Name: "Bad"}, meta)
				return err
			},
		},
		{
			name: "update group",
			run: func() error {
				_, err := svc.UpdateGroup(context.Background(), rc, UpdateGroupInput{ID: 90, Name: "Bad"}, meta)
				return err
			},
		},
		{
			name: "upsert group",
			run: func() error {
				_, err := svc.UpsertGroup(context.Background(), rc, UpsertGroupInput{ProjectID: 909, Name: "Bad"}, meta)
				return err
			},
		},
		{
			name: "create interface",
			run: func() error {
				_, err := svc.CreateInterface(context.Background(), rc, CreateInterfaceInput{ProjectID: 909, GroupID: 90, Title: "Bad", Method: "GET", Path: "/bad"}, meta)
				return err
			},
		},
		{
			name: "update interface",
			run: func() error {
				_, err := svc.UpdateInterface(context.Background(), rc, UpdateInterfaceInput{ID: 900, Title: "Bad"}, meta)
				return err
			},
		},
		{
			name: "upsert interface",
			run: func() error {
				_, err := svc.UpsertInterface(context.Background(), rc, UpsertInterfaceInput{CreateInterfaceInput: CreateInterfaceInput{ProjectID: 909, GroupID: 90, Title: "Bad", Method: "GET", Path: "/bad"}}, meta)
				return err
			},
		},
		{
			name: "upsert batch",
			run: func() error {
				_, err := svc.UpsertInterfacesBatch(context.Background(), rc, UpsertInterfacesBatchInput{ProjectID: 909, GroupID: 90, Items: []BatchInterfaceInput{{Title: "Bad", Method: "GET", Path: "/bad"}}}, meta)
				return err
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.run()
			if err == nil || !strings.Contains(err.Error(), "template") {
				t.Fatalf("expected template project rejection, got %v", err)
			}
		})
	}
}

type observableStores struct {
	Groups     *fakeGroupStore
	Projects   *fakeProjectStore
	Categories *fakeCategoryStore
	Interfaces *fakeInterfaceStore
	Logs       *fakeLogStore
}

func newServiceWithObservableFakes() (*Service, *observableStores) {
	stores := &observableStores{
		Groups: &fakeGroupStore{Items: []domain.Group{
			{ID: 1, Name: "core", Type: "public"},
			{ID: 2, Name: "other", Type: "public"},
		}},
		Projects: &fakeProjectStore{Items: []domain.Project{
			{ID: 101, GroupID: 1, Name: "orders"},
			{ID: 202, GroupID: 1, Name: "billing"},
		}},
		Categories: &fakeCategoryStore{Items: []domain.InterfaceCategory{{ID: 11, ProjectID: 101, Name: "Default"}}},
		Interfaces: &fakeInterfaceStore{Items: []domain.Interface{
			{ID: 44, ProjectID: 202, CatID: 22, Path: "/billing", Method: "GET", Title: "billing"},
		}, Updated: map[int64]bson.M{}},
		Logs: &fakeLogStore{},
	}
	return NewService(Deps{
		Groups:     stores.Groups,
		Projects:   stores.Projects,
		Categories: stores.Categories,
		Interfaces: stores.Interfaces,
		Logs:       stores.Logs,
	}), stores
}

type fakeGroupStore struct {
	Items []domain.Group
}

func (s *fakeGroupStore) Get(ctx context.Context, id int64) (*domain.Group, error) {
	for i := range s.Items {
		if s.Items[i].ID == id {
			return &s.Items[i], nil
		}
	}
	return nil, nil
}

func (s *fakeGroupStore) ListPublic(ctx context.Context) ([]domain.Group, error) {
	return s.Items, nil
}

func (s *fakeGroupStore) Search(ctx context.Context, keyword string, limit int64) ([]domain.Group, error) {
	var out []domain.Group
	for _, item := range s.Items {
		if item.Name == keyword {
			out = append(out, item)
		}
	}
	return out, nil
}

type fakeProjectStore struct {
	Items []domain.Project
}

func (s *fakeProjectStore) Get(ctx context.Context, id int64) (*domain.Project, error) {
	for i := range s.Items {
		if s.Items[i].ID == id {
			return &s.Items[i], nil
		}
	}
	return nil, nil
}

func (s *fakeProjectStore) ListByGroupWithPaging(ctx context.Context, groupID, page, limit int64) ([]domain.Project, error) {
	var out []domain.Project
	for _, item := range s.Items {
		if item.GroupID == groupID {
			out = append(out, item)
		}
	}
	return out, nil
}

func (s *fakeProjectStore) Search(ctx context.Context, keyword string, limit int64) ([]domain.Project, error) {
	var out []domain.Project
	for _, item := range s.Items {
		if item.Name == keyword {
			out = append(out, item)
		}
	}
	return out, nil
}

type fakeCategoryStore struct {
	Items   []domain.InterfaceCategory
	Created []domain.InterfaceCategory
	Updated map[int64]bson.M
	nextID  int64
}

func (s *fakeCategoryStore) Create(ctx context.Context, cat *domain.InterfaceCategory) error {
	if cat.ID == 0 {
		s.nextID++
		cat.ID = 1000 + s.nextID
	}
	s.Items = append(s.Items, *cat)
	s.Created = append(s.Created, *cat)
	return nil
}

func (s *fakeCategoryStore) Get(ctx context.Context, id int64) (*domain.InterfaceCategory, error) {
	for i := range s.Items {
		if s.Items[i].ID == id {
			return &s.Items[i], nil
		}
	}
	return nil, nil
}

func (s *fakeCategoryStore) FindByProjectAndName(ctx context.Context, projectID int64, name string) (*domain.InterfaceCategory, error) {
	for i := range s.Items {
		if s.Items[i].ProjectID == projectID && s.Items[i].Name == name {
			return &s.Items[i], nil
		}
	}
	return nil, nil
}

func (s *fakeCategoryStore) ListByProject(ctx context.Context, projectID int64) ([]domain.InterfaceCategory, error) {
	var out []domain.InterfaceCategory
	for _, item := range s.Items {
		if item.ProjectID == projectID {
			out = append(out, item)
		}
	}
	return out, nil
}

func (s *fakeCategoryStore) Update(ctx context.Context, id int64, updates bson.M) error {
	if s.Updated == nil {
		s.Updated = map[int64]bson.M{}
	}
	s.Updated[id] = updates
	return nil
}

type fakeInterfaceStore struct {
	Items   []domain.Interface
	Created []domain.Interface
	Updated map[int64]bson.M
	nextID  int64
}

func (s *fakeInterfaceStore) Create(ctx context.Context, iface *domain.Interface) error {
	if iface.ID == 0 {
		s.nextID++
		iface.ID = 2000 + s.nextID
	}
	s.Items = append(s.Items, *iface)
	s.Created = append(s.Created, *iface)
	return nil
}

func (s *fakeInterfaceStore) Get(ctx context.Context, id int64) (*domain.Interface, error) {
	for i := range s.Items {
		if s.Items[i].ID == id {
			return &s.Items[i], nil
		}
	}
	return nil, nil
}

func (s *fakeInterfaceStore) FindByPath(ctx context.Context, projectID int64, path, method string, projection bson.M) ([]domain.Interface, error) {
	var out []domain.Interface
	for _, item := range s.Items {
		if item.ProjectID == projectID && item.Path == path && item.Method == method {
			out = append(out, item)
		}
	}
	return out, nil
}

func (s *fakeInterfaceStore) ListByProjectWithPage(ctx context.Context, projectID, page, limit int64) ([]domain.Interface, error) {
	var filtered []domain.Interface
	for _, item := range s.Items {
		if item.ProjectID == projectID {
			filtered = append(filtered, item)
		}
	}
	start := int((page - 1) * limit)
	if start >= len(filtered) {
		return nil, nil
	}
	end := start + int(limit)
	if end > len(filtered) {
		end = len(filtered)
	}
	return append([]domain.Interface(nil), filtered[start:end]...), nil
}

func (s *fakeInterfaceStore) ListByCategoryWithPage(ctx context.Context, catID, page, limit int64) ([]domain.Interface, error) {
	var out []domain.Interface
	for _, item := range s.Items {
		if item.CatID == catID {
			out = append(out, item)
		}
	}
	return out, nil
}

func (s *fakeInterfaceStore) SearchByProject(ctx context.Context, projectID int64, keyword string, limit int64) ([]domain.Interface, error) {
	var out []domain.Interface
	for _, item := range s.Items {
		if item.ProjectID == projectID && (item.Title == keyword || item.Path == keyword) {
			out = append(out, item)
		}
	}
	return out, nil
}

func (s *fakeInterfaceStore) Update(ctx context.Context, id int64, updateFields bson.M) error {
	if s.Updated == nil {
		s.Updated = map[int64]bson.M{}
	}
	s.Updated[id] = updateFields
	for i := range s.Items {
		if s.Items[i].ID == id {
			if v, ok := updateFields["title"].(string); ok {
				s.Items[i].Title = v
			}
			if v, ok := updateFields["catid"].(int64); ok {
				s.Items[i].CatID = v
			}
			if v, ok := updateFields["path"].(string); ok {
				s.Items[i].Path = v
			}
			if v, ok := updateFields["method"].(string); ok {
				s.Items[i].Method = v
			}
			if v, ok := updateFields["req_body_type"].(string); ok {
				s.Items[i].ReqBodyType = v
			}
			if v, ok := updateFields["req_body_other"].(string); ok {
				s.Items[i].ReqBodyOther = v
			}
			if v, ok := updateFields["req_body_is_json_schema"].(bool); ok {
				s.Items[i].ReqBodyIsJSONSchema = v
			}
			if v, ok := updateFields["res_body_type"].(string); ok {
				s.Items[i].ResBodyType = v
			}
			if v, ok := updateFields["res_body"].(string); ok {
				s.Items[i].ResBody = v
			}
			if v, ok := updateFields["res_body_is_json_schema"].(bool); ok {
				s.Items[i].ResBodyIsJSONSchema = v
			}
		}
	}
	return nil
}

type fakeLogStore struct {
	Created []domain.Log
}

func (s *fakeLogStore) Create(ctx context.Context, log *domain.Log) error {
	s.Created = append(s.Created, *log)
	return nil
}
