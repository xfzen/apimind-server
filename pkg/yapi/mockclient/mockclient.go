package mockclient

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"apimind/pkg/yapi/mockscript"

	"github.com/go-resty/resty/v2"
)

type RequestSpec struct {
	Method      string
	URL         string
	Headers     map[string]string
	Query       map[string]string
	Body        any
	Files       []FileSpec
	PreScript   string
	AfterScript string
}

type FileSpec struct {
	FieldName string
	Path      string
	FileName  string
}

type ResponseSpec struct {
	Header     map[string][]string
	Body       any
	Status     int
	StatusText string
	RunTime    time.Duration
}

type Request = RequestSpec

type Response struct {
	StatusCode int
	Headers    http.Header
	Body       any
	RunTime    time.Duration
}

type Runner struct {
	client       *resty.Client
	scriptRunner *mockscript.Runner
}

func New(timeout time.Duration) *Runner {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &Runner{
		client:       resty.New().SetTimeout(timeout),
		scriptRunner: mockscript.NewRunner(mockscript.SandboxConfig{Enabled: true, Timeout: timeout}),
	}
}

func Run(ctx context.Context, client *resty.Client, script *mockscript.Runner, spec RequestSpec) (ResponseSpec, error) {
	if client == nil {
		client = resty.New()
	}
	if script == nil {
		script = mockscript.NewRunner(mockscript.SandboxConfig{Enabled: false})
	}
	r := &Runner{client: client, scriptRunner: script}
	return r.do(ctx, spec)
}

func (r *Runner) Do(req Request) (Response, error) {
	resp, err := r.do(context.Background(), req)
	if err != nil {
		return Response{}, err
	}
	return Response{
		StatusCode: resp.Status,
		Headers:    http.Header(resp.Header),
		Body:       resp.Body,
		RunTime:    resp.RunTime,
	}, nil
}

func (r *Runner) do(ctx context.Context, req RequestSpec) (ResponseSpec, error) {
	vars := map[string]any{
		"method":  strings.ToUpper(req.Method),
		"url":     req.URL,
		"headers": cloneStringMap(req.Headers),
		"query":   cloneStringMap(req.Query),
		"body":    req.Body,
	}
	if strings.TrimSpace(req.PreScript) != "" {
		result, err := r.scriptRunner.Run(ctx, vars, req.PreScript)
		if err != nil {
			return ResponseSpec{}, err
		}
		vars = result
	}

	start := time.Now()
	resp, err := r.send(ctx, vars, req.Files)
	if err != nil {
		return ResponseSpec{}, err
	}
	runTime := time.Since(start)

	body := decodeBody(resp)
	afterVars := map[string]any{
		"status":     resp.StatusCode(),
		"statusText": resp.Status(),
		"header":     resp.Header(),
		"body":       body,
		"runTime":    runTime.Milliseconds(),
	}
	if strings.TrimSpace(req.AfterScript) != "" {
		result, err := r.scriptRunner.Run(ctx, afterVars, req.AfterScript)
		if err != nil {
			return ResponseSpec{}, err
		}
		afterVars = result
		body = afterVars["body"]
	}

	status := resp.StatusCode()
	if v, ok := afterVars["status"]; ok {
		status = toInt(v, status)
	}
	return ResponseSpec{
		Header:     map[string][]string(resp.Header()),
		Body:       body,
		Status:     status,
		StatusText: asStringWithFallback(afterVars["statusText"], resp.Status()),
		RunTime:    runTime,
	}, nil
}

func (r *Runner) send(ctx context.Context, vars map[string]any, files []FileSpec) (*resty.Response, error) {
	method := strings.ToUpper(asString(vars["method"]))
	if method == "" {
		method = http.MethodGet
	}
	request := r.client.R().SetContext(ctx)
	for k, v := range toStringMap(vars["headers"]) {
		request.SetHeader(k, v)
	}
	if query := toStringMap(vars["query"]); len(query) > 0 {
		request.SetQueryParams(query)
	}
	if body := vars["body"]; body != nil {
		request.SetBody(body)
	}
	for _, file := range files {
		fieldName := file.FieldName
		if fieldName == "" {
			fieldName = "file"
		}
		request.SetFile(fieldName, file.Path)
	}
	return request.Execute(method, asString(vars["url"]))
}

func decodeBody(resp *resty.Response) any {
	ct := resp.Header().Get("Content-Type")
	if strings.Contains(ct, "json") {
		var v any
		if err := json.Unmarshal(resp.Body(), &v); err == nil {
			return v
		}
	}
	var v any
	if err := json.Unmarshal(resp.Body(), &v); err == nil {
		return v
	}
	return string(resp.Body())
}

func cloneStringMap(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func toStringMap(v any) map[string]string {
	out := map[string]string{}
	switch m := v.(type) {
	case map[string]string:
		return m
	case map[string]any:
		for k, v := range m {
			out[k] = asString(v)
		}
	}
	return out
}

func asString(v any) string {
	switch s := v.(type) {
	case string:
		return s
	default:
		return ""
	}
}

func asStringWithFallback(v any, fallback string) string {
	s := asString(v)
	if s == "" {
		return fallback
	}
	return s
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
