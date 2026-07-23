package mock

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"apimind/internal/domain"
	"apimind/pkg/yapi/jsoncompat"
	"apimind/pkg/yapi/mockjs"
	"apimind/pkg/yapi/mockschema"
	"apimind/pkg/yapi/mockscript"
	"apimind/pkg/yapi/response"

	"go.mongodb.org/mongo-driver/bson"
)

type ProjectStore interface {
	Get(ctx context.Context, id int64) (*domain.Project, error)
}

type InterfaceStore interface {
	FindByPath(ctx context.Context, projectID int64, path, method string, projection bson.M) ([]domain.Interface, error)
	FindByQueryPath(ctx context.Context, projectID int64, path, method string) ([]domain.Interface, error)
	ListByProject(ctx context.Context, projectID int64, projection bson.M) ([]domain.Interface, error)
}

type Dependencies struct {
	Projects     ProjectStore
	Interfaces   InterfaceStore
	ScriptRunner *mockscript.Runner
	Hook         AfterMockHook
}

func NewServer(deps Dependencies) http.Handler {
	if deps.ScriptRunner == nil {
		deps.ScriptRunner = mockscript.NewRunner(mockscript.SandboxConfig{Enabled: true, Timeout: 2 * time.Second})
	}
	if deps.Hook == nil {
		deps.Hook = NoopAfterMockHook{}
	}
	return &server{deps: deps}
}

type server struct {
	deps Dependencies
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	setCORS(w, r)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
		return
	}

	projectID, path, ok := splitMockPath(r.URL.Path)
	if !ok {
		writeEnvelope(w, http.StatusOK, response.Error(400, "projectId不能为空"))
		return
	}
	if s.deps.Projects == nil || s.deps.Interfaces == nil {
		writeEnvelope(w, http.StatusOK, response.Error(500, "mock server is not configured"))
		return
	}

	project, err := s.deps.Projects.Get(r.Context(), projectID)
	if err != nil {
		writeEnvelope(w, http.StatusOK, response.Error(403, err.Error()))
		return
	}
	if project == nil {
		writeEnvelope(w, http.StatusOK, response.Error(400, "不存在的项目"))
		return
	}

	relativePath := trimBasePath(path, project.BasePath)
	reqData, err := readRequestData(r)
	if err != nil {
		writeEnvelope(w, http.StatusOK, response.Error(400, err.Error()))
		return
	}
	iface, errResp, err := s.matchInterface(r.Context(), project.ID, relativePath, r.Method, reqData.Query)
	if err != nil {
		writeEnvelope(w, http.StatusOK, response.Error(409, err.Error()))
		return
	}
	if errResp != nil {
		writeEnvelope(w, http.StatusOK, *errResp)
		return
	}

	if project.Strict {
		if valid, msg := validateStrict(*iface, reqData); !valid {
			writeEnvelope(w, http.StatusOK, response.Error(404, "接口字段验证不通过, "+msg))
			return
		}
	}

	mockBody, err := buildMockBody(*project, *iface, reqData)
	if err != nil {
		writeEnvelope(w, http.StatusOK, response.Error(400, "解析出错，请检查。Error: "+err.Error()))
		return
	}

	mc := &Context{
		ProjectData:   project,
		InterfaceData: iface,
		Request:       reqData,
		MockJSON:      mockBody,
		ResHeader:     map[string]any{},
		HTTPCode:      http.StatusOK,
	}
	if project.IsMockOpen && strings.TrimSpace(project.ProjectMockScript) != "" {
		if err := s.runProjectScript(r.Context(), project.ProjectMockScript, mc, reqData); err != nil {
			writeEnvelope(w, http.StatusOK, response.Error(400, "解析出错，请检查。Error: "+err.Error()))
			return
		}
	}
	if err := s.deps.Hook.AfterMock(r.Context(), mc); err != nil {
		writeEnvelope(w, http.StatusOK, response.Error(409, err.Error()))
		return
	}
	if mc.DelayMillis > 0 {
		time.Sleep(time.Duration(mc.DelayMillis) * time.Millisecond)
	}
	for k, v := range mc.ResHeader {
		writeHeader(w, k, v)
	}
	status := mc.HTTPCode
	if status == 0 {
		status = http.StatusOK
	}
	writeRaw(w, status, mc.MockJSON)
}

func (s *server) matchInterface(ctx context.Context, projectID int64, path, method string, query map[string]string) (*domain.Interface, *response.Envelope, error) {
	method = strings.ToUpper(method)
	exact, err := s.deps.Interfaces.FindByPath(ctx, projectID, path, method, nil)
	if err != nil {
		return nil, nil, err
	}
	if len(exact) > 1 {
		errResp := response.Error(405, "存在多个api，请检查数据库")
		return nil, &errResp, nil
	}
	if len(exact) == 1 {
		return &exact[0], nil, nil
	}

	queryPathMatches, err := s.deps.Interfaces.FindByQueryPath(ctx, projectID, path, method)
	if err != nil {
		return nil, nil, err
	}
	if len(queryPathMatches) > 0 {
		var matched []domain.Interface
		for _, item := range queryPathMatches {
			if queryPathParamsMatch(item.QueryPath.Params, query) {
				matched = append(matched, item)
			}
		}
		if len(matched) > 1 {
			errResp := response.Error(405, "存在多个api，请检查数据库")
			return nil, &errResp, nil
		}
		if len(matched) == 1 {
			return &matched[0], nil, nil
		}
	}

	list, err := s.deps.Interfaces.ListByProject(ctx, projectID, nil)
	if err != nil {
		return nil, nil, err
	}
	var matched []domain.Interface
	bestWeight := -1
	for _, item := range list {
		if strings.ToUpper(item.Method) != method {
			continue
		}
		params, weight, ok := matchPath(path, item.Path)
		if !ok {
			continue
		}
		for k, v := range params {
			query[k] = v
		}
		if weight > bestWeight {
			bestWeight = weight
			matched = []domain.Interface{item}
		} else if weight == bestWeight {
			matched = append(matched, item)
		}
	}
	if len(matched) > 1 {
		errResp := response.Error(405, "存在多个api，请检查数据库")
		return nil, &errResp, nil
	}
	if len(matched) == 1 {
		return &matched[0], nil, nil
	}
	errResp := response.Error(404, fmt.Sprintf("不存在的api, 当前请求path为 %s， 请求方法为 %s ，请确认是否定义此请求。", path, method))
	return nil, &errResp, nil
}

func queryPathParamsMatch(params []domain.InterfaceQueryParam, query map[string]string) bool {
	if len(params) == 0 {
		return false
	}
	for _, item := range params {
		if query[item.Name] != item.Value {
			return false
		}
	}
	return true
}

func (s *server) runProjectScript(ctx context.Context, script string, mc *Context, req requestData) error {
	vars := map[string]any{
		"projectData":   mc.ProjectData,
		"interfaceData": mc.InterfaceData,
		"request":       mc.Request,
		"query":         req.Query,
		"body":          req.Body,
		"mockJson":      mc.MockJSON,
		"resHeader":     mc.ResHeader,
		"httpCode":      mc.HTTPCode,
		"delay":         mc.DelayMillis,
	}
	got, err := s.deps.ScriptRunner.Run(ctx, vars, script)
	if err != nil {
		return err
	}
	mc.MockJSON = got["mockJson"]
	mc.ResHeader = toAnyMap(got["resHeader"])
	mc.HTTPCode = toInt(got["httpCode"], mc.HTTPCode)
	mc.DelayMillis = toInt(got["delay"], mc.DelayMillis)
	return nil
}

func buildMockBody(project domain.Project, iface domain.Interface, req requestData) (any, error) {
	if strings.TrimSpace(iface.ResBody) == "" {
		return map[string]any{}, nil
	}
	if iface.ResBodyType == "json" && iface.ResBodyIsJSONSchema {
		return mockschema.MockDraft04([]byte(iface.ResBody), time.Now().UnixNano())
	}
	if iface.ResBodyType == "json" {
		var parsed any
		var err error
		if project.IsJSON5 {
			parsed, err = jsoncompat.ParseLoose([]byte(iface.ResBody))
		} else {
			parsed, err = jsoncompat.Parse([]byte(iface.ResBody))
		}
		if err != nil {
			return nil, err
		}
		parsed = applyMockExtra(parsed, req)
		return mockjs.MockTemplate(parsed, time.Now().UnixNano())
	}
	return iface.ResBody, nil
}

func applyMockExtra(v any, req requestData) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, v := range x {
			out[k] = applyMockExtra(v, req)
		}
		return out
	case []any:
		out := make([]any, 0, len(x))
		for _, item := range x {
			out = append(out, applyMockExtra(item, req))
		}
		return out
	case string:
		return replaceMockExtraString(x, req)
	default:
		return v
	}
}

func replaceMockExtraString(s string, req requestData) string {
	replacers := map[string]func(string) string{
		"query.": func(name string) string { return req.Query[name] },
		"body.":  func(name string) string { return lookupBody(req.Body, name) },
		"params.": func(name string) string {
			if v := req.Query[name]; v != "" {
				return v
			}
			return lookupBody(req.Body, name)
		},
	}
	for prefix, lookup := range replacers {
		for {
			start := strings.Index(s, "${"+prefix)
			if start < 0 {
				break
			}
			end := strings.IndexByte(s[start:], '}')
			if end < 0 {
				break
			}
			end += start
			name := s[start+len("${"+prefix) : end]
			if before, filter, ok := strings.Cut(name, "|"); ok && filter == "regexp" {
				name = before
			}
			s = s[:start] + lookup(name) + s[end+1:]
		}
	}
	return s
}

func lookupBody(body any, name string) string {
	if m, ok := body.(map[string]any); ok {
		if v, ok := m[name]; ok {
			return fmt.Sprint(v)
		}
	}
	return ""
}

func splitMockPath(path string) (int64, string, bool) {
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(parts) < 2 || parts[0] != "mock" || parts[1] == "" {
		return 0, "", false
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return 0, "", false
	}
	rest := "/"
	if len(parts) > 2 {
		rest += strings.Join(parts[2:], "/")
	}
	return id, rest, true
}

func trimBasePath(path, base string) string {
	if base == "" || base == "/" {
		return path
	}
	if strings.HasPrefix(path, base) {
		trimmed := strings.TrimPrefix(path, base)
		if trimmed == "" {
			return "/"
		}
		if strings.HasPrefix(trimmed, "/") {
			return trimmed
		}
		return "/" + trimmed
	}
	return path
}

func setCORS(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin == "" {
		origin = "*"
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	if requested := r.Header.Get("Access-Control-Request-Headers"); requested != "" {
		w.Header().Set("Access-Control-Allow-Headers", requested)
	}
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, HEADER, PATCH, OPTIONS")
	w.Header().Set("Access-Control-Max-Age", "1728000")
}

func writeEnvelope(w http.ResponseWriter, status int, env response.Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(env)
}

func writeRaw(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if s, ok := body.(string); ok {
		_, _ = w.Write([]byte(s))
		return
	}
	_ = json.NewEncoder(w).Encode(body)
}

func writeHeader(w http.ResponseWriter, key string, value any) {
	if key == "" || value == nil {
		return
	}
	switch v := value.(type) {
	case string:
		w.Header().Add(key, v)
	case []string:
		for _, item := range v {
			w.Header().Add(key, item)
		}
	case []any:
		for _, item := range v {
			if s, ok := item.(string); ok {
				w.Header().Add(key, s)
			}
		}
	}
}

func toAnyMap(v any) map[string]any {
	out := map[string]any{}
	switch m := v.(type) {
	case map[string]any:
		return m
	case map[string]string:
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

func toInt(v any, fallback int) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return fallback
	}
}
