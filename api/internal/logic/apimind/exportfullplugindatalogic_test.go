package apimind

import (
	"testing"

	"apimind/internal/domain"
)

func TestExportFullCategoryUsesYApiPluginShape(t *testing.T) {
	project := domain.Project{BasePath: "/api/v1", Name: "demo", Desc: "project desc"}
	cat := domain.InterfaceCategory{Name: "cat", Desc: "cat desc", AddTime: 1, UpTime: 2, Index: 3}
	iface := domain.Interface{
		ID:          10,
		Title:       "ping",
		Path:        "/ping",
		Method:      "GET",
		ProjectID:   20,
		CatID:       30,
		UID:         40,
		EditUID:     50,
		Status:      "done",
		QueryPath:   domain.InterfaceQueryPath{Path: "/ping", Params: []domain.InterfaceQueryParam{{Name: "id", Value: "1"}}},
		ReqQuery:    nil,
		ReqHeaders:  nil,
		ReqParams:   nil,
		ReqBodyForm: nil,
		Tag:         nil,
	}

	got := exportFullCategory(project, cat, []domain.Interface{iface})

	if got["proBasepath"] != "/api/v1" || got["proName"] != "demo" || got["proDescription"] != "project desc" {
		t.Fatalf("project metadata mismatch: %#v", got)
	}
	list, ok := got["list"].([]map[string]any)
	if !ok || len(list) != 1 {
		t.Fatalf("list mismatch: %#v", got["list"])
	}
	api := list[0]
	if api["path"] != "/api/v1/ping" {
		t.Fatalf("path mismatch: %#v", api["path"])
	}
	queryPath, ok := api["query_path"].(domain.InterfaceQueryPath)
	if !ok || queryPath.Path != "/api/v1/ping" {
		t.Fatalf("query_path mismatch: %#v", api["query_path"])
	}
	if _, ok := api["_id"]; ok {
		t.Fatalf("export should not include _id: %#v", api)
	}
	if _, ok := api["uid"]; ok {
		t.Fatalf("export should not include uid: %#v", api)
	}
	if reqQuery, ok := api["req_query"].([]domain.InterfaceKeyValue); !ok || reqQuery == nil {
		t.Fatalf("req_query should be an empty array, got %#v", api["req_query"])
	}
}

func TestExportCategoryWithoutFullPathUsesDataExportShape(t *testing.T) {
	project := domain.Project{BasePath: "/api/v1", Name: "demo"}
	cat := domain.InterfaceCategory{Name: "cat"}
	iface := domain.Interface{
		Title:     "ping",
		Path:      "/ping",
		Method:    "GET",
		QueryPath: domain.InterfaceQueryPath{Path: "/ping"},
	}

	got := exportCategory(project, cat, []domain.Interface{iface}, false)

	if _, ok := got["proBasepath"]; ok {
		t.Fatalf("normal data export should not include proBasepath: %#v", got)
	}
	list, ok := got["list"].([]map[string]any)
	if !ok || len(list) != 1 {
		t.Fatalf("list mismatch: %#v", got["list"])
	}
	api := list[0]
	if api["path"] != "/ping" {
		t.Fatalf("path mismatch: %#v", api["path"])
	}
	queryPath, ok := api["query_path"].(domain.InterfaceQueryPath)
	if !ok || queryPath.Path != "/ping" {
		t.Fatalf("query_path mismatch: %#v", api["query_path"])
	}
}

func TestExportSwaggerV2UsesOpenAPIV2Shape(t *testing.T) {
	project := domain.Project{Name: "demo", Desc: "desc", BasePath: "/api"}
	cat := exportCategory(project, domain.InterfaceCategory{Name: "cat"}, []domain.Interface{{
		Title:    "ping",
		Path:     "/ping",
		Method:   "GET",
		Markdown: "doc",
		ReqQuery: []domain.InterfaceKeyValue{{Name: "q", Desc: "query", Required: "1"}},
	}}, false)

	got := exportSwaggerV2(project, []map[string]any{cat})

	if got["swagger"] != "2.0" || got["basePath"] != "/api" {
		t.Fatalf("swagger metadata mismatch: %#v", got)
	}
	paths, ok := got["paths"].(map[string]any)
	if !ok {
		t.Fatalf("paths mismatch: %#v", got["paths"])
	}
	pathItem, ok := paths["/ping"].(map[string]any)
	if !ok {
		t.Fatalf("path item missing: %#v", paths)
	}
	get, ok := pathItem["get"].(map[string]any)
	if !ok || get["summary"] != "ping" {
		t.Fatalf("get operation mismatch: %#v", pathItem["get"])
	}
	params, ok := get["parameters"].([]map[string]any)
	if !ok || len(params) != 1 || params[0]["name"] != "q" || params[0]["in"] != "query" {
		t.Fatalf("parameters mismatch: %#v", get["parameters"])
	}
}

func TestJoinYapiPath(t *testing.T) {
	tests := map[string]struct {
		base string
		path string
		want string
	}{
		"both slash":     {base: "/api/", path: "/users", want: "/api/users"},
		"base no slash":  {base: "api", path: "users", want: "/api/users"},
		"path only":      {path: "users", want: "/users"},
		"base path only": {base: "/api", want: "/api"},
		"base only":      {base: "api", want: "/api"},
	}
	for name, tt := range tests {
		if got := joinYapiPath(tt.base, tt.path); got != tt.want {
			t.Fatalf("%s: got %q, want %q", name, got, tt.want)
		}
	}
}
