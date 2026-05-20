package export

import (
	"context"
	"encoding/json"
	"testing"

	"apimind/internal/domain"
)

type fakeProjectRepository struct {
	project *domain.Project
}

func (r fakeProjectRepository) Get(ctx context.Context, id int64) (*domain.Project, error) {
	return r.project, nil
}

type fakeCategoryRepository struct {
	cats []domain.InterfaceCategory
}

func (r fakeCategoryRepository) ListByProject(ctx context.Context, projectID int64) ([]domain.InterfaceCategory, error) {
	return r.cats, nil
}

type fakeInterfaceRepository struct {
	byCat map[int64][]domain.Interface
}

func (r fakeInterfaceRepository) ListByStatus(ctx context.Context, catID int64, status string) ([]domain.Interface, error) {
	return r.byCat[catID], nil
}

func newTestService() *Service {
	return NewService(
		fakeProjectRepository{project: &domain.Project{ID: 1, Name: "demo", Desc: "desc", BasePath: "/api/v1"}},
		fakeCategoryRepository{cats: []domain.InterfaceCategory{{ID: 10, Name: "cat", Desc: "cat desc"}}},
		fakeInterfaceRepository{byCat: map[int64][]domain.Interface{
			10: {{
				Title:     "ping",
				Path:      "/ping/{id}",
				Method:    "GET",
				QueryPath: domain.InterfaceQueryPath{Path: "/ping/{id}"},
				ReqParams: []domain.InterfaceSimpleParam{{Name: "id", Desc: "resource id"}},
				ReqQuery:  []domain.InterfaceKeyValue{{Name: "q", Desc: "query", Required: "1"}},
			}},
		}},
	)
}

func TestDataExportJSONUsesRelativeInterfacePath(t *testing.T) {
	file, code, msg, err := newTestService().DataExport(context.Background(), 1, "json", "all")
	if err != nil || code != 0 {
		t.Fatalf("DataExport failed: code=%d msg=%q err=%v", code, msg, err)
	}

	var cats []map[string]any
	if err := json.Unmarshal(file.Body, &cats); err != nil {
		t.Fatalf("unmarshal export body: %v", err)
	}
	api := cats[0]["list"].([]any)[0].(map[string]any)
	if api["path"] != "/ping/{id}" {
		t.Fatalf("data export should keep relative path, got %#v", api["path"])
	}
	if _, ok := cats[0]["proBasepath"]; ok {
		t.Fatalf("data export should not include project metadata: %#v", cats[0])
	}
}

func TestFullPathJSONIncludesProjectBasePath(t *testing.T) {
	data, code, msg, err := newTestService().FullPathJSON(context.Background(), 1, "all")
	if err != nil || code != 0 {
		t.Fatalf("FullPathJSON failed: code=%d msg=%q err=%v", code, msg, err)
	}

	cats := data.([]map[string]any)
	if cats[0]["proBasepath"] != "/api/v1" {
		t.Fatalf("missing project basepath: %#v", cats[0])
	}
	api := cats[0]["list"].([]map[string]any)[0]
	if api["path"] != "/api/v1/ping/{id}" {
		t.Fatalf("full export should include base path, got %#v", api["path"])
	}
	queryPath := api["query_path"].(domain.InterfaceQueryPath)
	if queryPath.Path != "/api/v1/ping/{id}" {
		t.Fatalf("full export query_path should include base path, got %#v", queryPath.Path)
	}
}

func TestSwaggerV2IncludesProjectMetadataAndParameters(t *testing.T) {
	file, code, msg, err := newTestService().SwaggerV2(context.Background(), 1, "all")
	if err != nil || code != 0 {
		t.Fatalf("SwaggerV2 failed: code=%d msg=%q err=%v", code, msg, err)
	}

	var doc map[string]any
	if err := json.Unmarshal(file.Body, &doc); err != nil {
		t.Fatalf("unmarshal swagger body: %v", err)
	}
	if doc["swagger"] != "2.0" || doc["basePath"] != "/api/v1" {
		t.Fatalf("swagger metadata mismatch: %#v", doc)
	}
	paths := doc["paths"].(map[string]any)
	get := paths["/ping/{id}"].(map[string]any)["get"].(map[string]any)
	params := get["parameters"].([]any)
	if len(params) != 2 {
		t.Fatalf("expected path and query params, got %#v", params)
	}
}
