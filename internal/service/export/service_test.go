package export

import (
	"context"
	"encoding/json"
	"strings"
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

type fakeWikiRepository struct {
	wiki *domain.Wiki
}

func (r fakeWikiRepository) Get(ctx context.Context, projectID int64) (*domain.Wiki, error) {
	return r.wiki, nil
}

func newTestService() *Service {
	return NewService(
		fakeProjectRepository{project: &domain.Project{ID: 1, Name: "demo", Desc: "desc", BasePath: "/api/v1"}},
		fakeCategoryRepository{cats: []domain.InterfaceCategory{{ID: 10, Name: "cat", Desc: "cat desc"}}},
		fakeInterfaceRepository{byCat: map[int64][]domain.Interface{
			10: {{
				Title:               "ping",
				Path:                "/ping/{id}",
				Method:              "GET",
				Desc:                "ping desc",
				QueryPath:           domain.InterfaceQueryPath{Path: "/ping/{id}"},
				ReqParams:           []domain.InterfaceSimpleParam{{Name: "id", Desc: "resource id", Example: "42"}},
				ReqQuery:            []domain.InterfaceKeyValue{{Name: "q", Desc: "query", Required: "1", Example: "hello"}},
				ReqHeaders:          []domain.InterfaceKeyValue{{Name: "X-Trace", Value: "trace-id", Desc: "trace header", Required: "0", Example: "abc"}},
				ReqBodyType:         "json",
				ReqBodyOther:        `{"name":"demo"}`,
				ResBodyType:         "json",
				ResBody:             `{"ok":true}`,
				ResBodyIsJSONSchema: false,
			}},
		}},
		fakeWikiRepository{wiki: &domain.Wiki{ProjectID: 1, Desc: "shared wiki"}},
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

func TestDataExportMarkdownIncludesInterfaceDetails(t *testing.T) {
	file, code, msg, err := newTestService().DataExport(context.Background(), 1, "markdown", "all", false)
	if err != nil || code != 0 {
		t.Fatalf("DataExport failed: code=%d msg=%q err=%v", code, msg, err)
	}

	body := string(file.Body)
	for _, want := range []string{
		"### 基本信息",
		"**Path：** /api/v1/ping/{id}",
		"**Headers**",
		"| X-Trace",
		"**路径参数**",
		"| id |",
		"**Query**",
		"| q |",
		"**Body**",
		`{"name":"demo"}`,
		"### 返回数据",
		`{"ok":true}`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("markdown export missing %q in:\n%s", want, body)
		}
	}
}

func TestDataExportMarkdownIncludesWikiWhenRequested(t *testing.T) {
	file, code, msg, err := newTestService().DataExport(context.Background(), 1, "markdown", "all", true)
	if err != nil || code != 0 {
		t.Fatalf("DataExport failed: code=%d msg=%q err=%v", code, msg, err)
	}

	body := string(file.Body)
	if !strings.Contains(body, "### 公共信息") || !strings.Contains(body, "shared wiki") {
		t.Fatalf("markdown export should include wiki content when requested:\n%s", body)
	}
}

func TestDataExportHTMLRendersInterfaceDocument(t *testing.T) {
	file, code, msg, err := newTestService().DataExport(context.Background(), 1, "html", "all", false)
	if err != nil || code != 0 {
		t.Fatalf("DataExport failed: code=%d msg=%q err=%v", code, msg, err)
	}

	body := string(file.Body)
	for _, want := range []string{
		"<!DOCTYPE html>",
		"<h1",
		"demo",
		"<table",
		"<th>参数名称</th>",
		"<pre><code>",
		`{&#34;ok&#34;:true}`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("html export missing %q in:\n%s", want, body)
		}
	}
	if strings.Contains(body, "<pre># demo") || strings.Contains(body, "**Headers**") {
		t.Fatalf("html export should render markdown instead of wrapping raw markdown:\n%s", body)
	}
}

func TestDataExportHTMLIncludesYapiStyleNavigation(t *testing.T) {
	file, code, msg, err := newTestService().DataExport(context.Background(), 1, "html", "all", false)
	if err != nil || code != 0 {
		t.Fatalf("DataExport failed: code=%d msg=%q err=%v", code, msg, err)
	}

	body := string(file.Body)
	for _, want := range []string{
		`class="table-of-contents"`,
		`class="content-right"`,
		`href="#cat-0"`,
		`href="#api-0-0"`,
		`<h1 id="cat-0">`,
		`<h2 id="api-0-0">`,
		`.table-of-contents a.active`,
		`function setActive(hash)`,
		`window.addEventListener("hashchange"`,
		`@media(max-width:900px)`,
		">cat</a>",
		">ping</a>",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("html export navigation missing %q in:\n%s", want, body)
		}
	}
}

func TestDataExportHTMLIncludesWikiWhenRequested(t *testing.T) {
	file, code, msg, err := newTestService().DataExport(context.Background(), 1, "html", "all", true)
	if err != nil || code != 0 {
		t.Fatalf("DataExport failed: code=%d msg=%q err=%v", code, msg, err)
	}

	body := string(file.Body)
	if !strings.Contains(body, "公共信息") || !strings.Contains(body, "shared wiki") {
		t.Fatalf("html export should include wiki content when requested:\n%s", body)
	}
}

func TestDataExportRendersJSONSchemaTables(t *testing.T) {
	service := newTestService()
	service.Interfaces = fakeInterfaceRepository{byCat: map[int64][]domain.Interface{
		10: {{
			Title:               "schema",
			Path:                "/schema",
			Method:              "POST",
			ReqBodyType:         "json",
			ReqBodyIsJSONSchema: true,
			ReqBodyOther:        `{"type":"object","properties":{"name":{"type":"string","description":"item name"}}}`,
			ResBodyType:         "json",
			ResBodyIsJSONSchema: true,
			ResBody:             `{"type":"object","properties":{"ok":{"type":"boolean","description":"success"}}}`,
		}},
	}}

	mdFile, code, msg, err := service.DataExport(context.Background(), 1, "markdown", "all", false)
	if err != nil || code != 0 {
		t.Fatalf("DataExport markdown failed: code=%d msg=%q err=%v", code, msg, err)
	}
	md := string(mdFile.Body)
	if !strings.Contains(md, "| name | string |") || !strings.Contains(md, "| ok | boolean |") {
		t.Fatalf("markdown schema table missing expected properties:\n%s", md)
	}

	htmlFile, code, msg, err := service.DataExport(context.Background(), 1, "html", "all", false)
	if err != nil || code != 0 {
		t.Fatalf("DataExport html failed: code=%d msg=%q err=%v", code, msg, err)
	}
	body := string(htmlFile.Body)
	if !strings.Contains(body, `<table class="schema-table">`) || !strings.Contains(body, "<td>name</td>") || !strings.Contains(body, "<td>ok</td>") {
		t.Fatalf("html schema table missing expected properties:\n%s", body)
	}
	if strings.Contains(body, `<pre><code></code></pre>`) {
		t.Fatalf("html schema table should not be preceded by an empty code block:\n%s", body)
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
	if len(params) != 4 {
		t.Fatalf("expected header, path, query, and body params, got %#v", params)
	}
}

func TestSwaggerV2IncludesBodyAndResponseSchema(t *testing.T) {
	service := newTestService()
	service.Interfaces = fakeInterfaceRepository{byCat: map[int64][]domain.Interface{
		10: {{
			Title:               "create",
			Path:                "/items",
			Method:              "POST",
			ReqBodyType:         "json",
			ReqBodyOther:        `{"type":"object","properties":{"name":{"type":"string"}}}`,
			ResBodyType:         "json",
			ResBodyIsJSONSchema: true,
			ResBody:             `{"type":"object","properties":{"ok":{"type":"boolean"}}}`,
		}},
	}}

	file, code, msg, err := service.SwaggerV2(context.Background(), 1, "all")
	if err != nil || code != 0 {
		t.Fatalf("SwaggerV2 failed: code=%d msg=%q err=%v", code, msg, err)
	}

	var doc map[string]any
	if err := json.Unmarshal(file.Body, &doc); err != nil {
		t.Fatalf("unmarshal swagger body: %v", err)
	}
	post := doc["paths"].(map[string]any)["/items"].(map[string]any)["post"].(map[string]any)
	consumes := post["consumes"].([]any)
	if consumes[0] != "application/json" {
		t.Fatalf("expected json consumes, got %#v", consumes)
	}
	params := post["parameters"].([]any)
	bodyParam := params[0].(map[string]any)
	if bodyParam["in"] != "body" || bodyParam["name"] != "root" {
		t.Fatalf("expected body root parameter, got %#v", bodyParam)
	}
	resp := post["responses"].(map[string]any)["200"].(map[string]any)
	schema := resp["schema"].(map[string]any)
	if schema["type"] != "object" {
		t.Fatalf("expected response schema, got %#v", schema)
	}
}
