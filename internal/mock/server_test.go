package mock

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"apimind/internal/domain"
	"apimind/pkg/yapi/mockscript"

	"go.mongodb.org/mongo-driver/bson"
)

func TestServerExactPathAndMockJS(t *testing.T) {
	h := testServer([]domain.Interface{{
		ID:          1,
		ProjectID:   11,
		Method:      "GET",
		Path:        "/hello",
		ResBodyType: "json",
		ResBody:     `{"name":"@name"}`,
	}})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/mock/11/api/hello", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["errcode"] != nil || body["name"] == "@name" || body["name"] == "" {
		t.Fatalf("unexpected raw mock body: %s", rr.Body.String())
	}
}

func TestServerMockExtraInterpolation(t *testing.T) {
	h := testServer([]domain.Interface{{
		ID:          1,
		ProjectID:   11,
		Method:      "GET",
		Path:        "/echo",
		ResBodyType: "json",
		ResBody:     `{"id":"${query.id}","same":"${params.id}"}`,
	}})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/mock/11/api/echo?id=123", nil))
	if !strings.Contains(rr.Body.String(), `"id":"123"`) || !strings.Contains(rr.Body.String(), `"same":"123"`) {
		t.Fatalf("mock-extra interpolation failed: %s", rr.Body.String())
	}
}

func TestServerQueryPathMatch(t *testing.T) {
	h := testServer([]domain.Interface{{
		ID:          1,
		ProjectID:   11,
		Method:      "GET",
		Path:        "/echo?mode=ok",
		QueryPath:   domain.InterfaceQueryPath{Path: "/echo", Params: []domain.InterfaceQueryParam{{Name: "mode", Value: "ok"}}},
		ResBodyType: "json",
		ResBody:     `{"mode":"${query.mode}"}`,
	}})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/mock/11/api/echo?mode=ok", nil))
	if !strings.Contains(rr.Body.String(), `"mode":"ok"`) {
		t.Fatalf("query_path match failed: %s", rr.Body.String())
	}
}

func TestServerDynamicPath(t *testing.T) {
	h := testServer([]domain.Interface{{
		ID:          1,
		ProjectID:   11,
		Method:      "GET",
		Path:        "/users/{id}",
		ResBodyType: "json",
		ResBody:     `{"ok":true}`,
	}})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/mock/11/api/users/123", nil))
	if !strings.Contains(rr.Body.String(), `"ok":true`) {
		t.Fatalf("unexpected body: %s", rr.Body.String())
	}
}

func TestServerStrictQueryFailure(t *testing.T) {
	h := testServerWithProject(domain.Project{ID: 11, BasePath: "/api", Strict: true}, []domain.Interface{{
		ID:          1,
		ProjectID:   11,
		Method:      "GET",
		Path:        "/users",
		ReqQuery:    []domain.InterfaceKeyValue{{Name: "id", Required: "1"}},
		ResBodyType: "json",
		ResBody:     `{"ok":true}`,
	}})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/mock/11/api/users", nil))
	if !strings.Contains(rr.Body.String(), `"errcode":404`) || !strings.Contains(rr.Body.String(), "缺少必须字段 id") {
		t.Fatalf("unexpected validation body: %s", rr.Body.String())
	}
}

func TestServerSchemaMockAndProjectScript(t *testing.T) {
	h := testServerWithProject(domain.Project{
		ID:                11,
		BasePath:          "/api",
		IsMockOpen:        true,
		ProjectMockScript: `context.mockJson.scripted = true; context.resHeader["X-Mock"] = "yes"; context.resHeader["Set-Cookie"] = "sid=1"; context.httpCode = 201; context.delay = 1;`,
	}, []domain.Interface{{
		ID:                  1,
		ProjectID:           11,
		Method:              "GET",
		Path:                "/schema",
		ResBodyType:         "json",
		ResBodyIsJSONSchema: true,
		ResBody:             `{"type":"object","properties":{"email":{"type":"string","format":"email"}}}`,
	}})
	rr := httptest.NewRecorder()
	start := time.Now()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/mock/11/api/schema", nil))
	if rr.Code != 201 || rr.Header().Get("X-Mock") != "yes" || rr.Header().Get("Set-Cookie") != "sid=1" || time.Since(start) < time.Millisecond {
		t.Fatalf("script was not applied: code=%d header=%s body=%s", rr.Code, rr.Header().Get("X-Mock"), rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), `"scripted":true`) || !strings.Contains(rr.Body.String(), "mock@example.com") {
		t.Fatalf("unexpected schema mock body: %s", rr.Body.String())
	}
}

func TestServerAdvancedMockHookOverridesResponse(t *testing.T) {
	h := NewServer(Dependencies{
		Projects:   fakeProjectStore{project: domain.Project{ID: 11, BasePath: "/api"}},
		Interfaces: fakeInterfaceStore{items: []domain.Interface{{ID: 1, ProjectID: 11, Method: "GET", Path: "/advanced", ResBodyType: "json", ResBody: `{"base":true}`}}},
		Hook: fakeAfterMockHook{fn: func(ctx context.Context, mc *Context) error {
			mc.MockJSON = map[string]any{"advanced": true}
			mc.ResHeader = map[string]any{"X-Advanced": "yes"}
			mc.HTTPCode = http.StatusAccepted
			return nil
		}},
	})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/mock/11/api/advanced?mode=case", nil))
	if rr.Code != http.StatusAccepted || rr.Header().Get("X-Advanced") != "yes" || !strings.Contains(rr.Body.String(), `"advanced":true`) {
		t.Fatalf("advanced mock hook did not override response: code=%d header=%s body=%s", rr.Code, rr.Header().Get("X-Advanced"), rr.Body.String())
	}
}

func TestServerOldErrorBodiesAndCORS(t *testing.T) {
	h := testServer([]domain.Interface{})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/mock/11/api/missing", nil))
	if !strings.Contains(rr.Body.String(), `"errcode":404`) || !strings.Contains(rr.Body.String(), "不存在的api") {
		t.Fatalf("unexpected not found body: %s", rr.Body.String())
	}

	h = testServer([]domain.Interface{
		{ID: 1, ProjectID: 11, Method: "GET", Path: "/dup"},
		{ID: 2, ProjectID: 11, Method: "GET", Path: "/dup"},
	})
	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/mock/11/api/dup", nil))
	if !strings.Contains(rr.Body.String(), `"errcode":405`) {
		t.Fatalf("unexpected duplicate body: %s", rr.Body.String())
	}

	rr = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/mock/11/api/missing", nil)
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Origin", "http://example.com")
	h.ServeHTTP(rr, req)
	if rr.Body.String() != "ok" || rr.Header().Get("Access-Control-Allow-Origin") != "http://example.com" {
		t.Fatalf("unexpected cors response: status=%d body=%s headers=%v", rr.Code, rr.Body.String(), rr.Header())
	}

	rr = httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodOptions, "/mock/11/api/missing", nil))
	if rr.Code != http.StatusOK || rr.Body.String() != "ok" {
		t.Fatalf("unexpected bare options response: status=%d body=%s headers=%v", rr.Code, rr.Body.String(), rr.Header())
	}
}

type fakeAfterMockHook struct {
	fn func(context.Context, *Context) error
}

func (h fakeAfterMockHook) AfterMock(ctx context.Context, mc *Context) error {
	return h.fn(ctx, mc)
}

func testServer(ifaces []domain.Interface) http.Handler {
	return testServerWithProject(domain.Project{ID: 11, BasePath: "/api"}, ifaces)
}

func testServerWithProject(project domain.Project, ifaces []domain.Interface) http.Handler {
	return NewServer(Dependencies{
		Projects:     fakeProjectStore{project: project},
		Interfaces:   fakeInterfaceStore{items: ifaces},
		ScriptRunner: mockscript.NewRunner(mockscript.SandboxConfig{Enabled: true, Timeout: time.Second}),
	})
}

type fakeProjectStore struct {
	project domain.Project
}

func (s fakeProjectStore) Get(ctx context.Context, id int64) (*domain.Project, error) {
	if s.project.ID != id {
		return nil, nil
	}
	project := s.project
	return &project, nil
}

type fakeInterfaceStore struct {
	items []domain.Interface
}

func (s fakeInterfaceStore) FindByPath(ctx context.Context, projectID int64, path, method string, projection bson.M) ([]domain.Interface, error) {
	var out []domain.Interface
	for _, item := range s.items {
		if item.ProjectID == projectID && item.Path == path && strings.EqualFold(item.Method, method) {
			out = append(out, item)
		}
	}
	return out, nil
}

func (s fakeInterfaceStore) FindByQueryPath(ctx context.Context, projectID int64, path, method string) ([]domain.Interface, error) {
	var out []domain.Interface
	for _, item := range s.items {
		if item.ProjectID == projectID && item.QueryPath.Path == path && strings.EqualFold(item.Method, method) {
			out = append(out, item)
		}
	}
	return out, nil
}

func (s fakeInterfaceStore) ListByProject(ctx context.Context, projectID int64, projection bson.M) ([]domain.Interface, error) {
	var out []domain.Interface
	for _, item := range s.items {
		if item.ProjectID == projectID {
			out = append(out, item)
		}
	}
	return out, nil
}
