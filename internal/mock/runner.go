package mock

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"apimind/internal/domain"
	"apimind/pkg/yapi/mockclient"
	"apimind/pkg/yapi/mockscript"

	"github.com/go-resty/resty/v2"
)

type RunResult struct {
	ID         int64               `json:"id"`
	Name       string              `json:"name"`
	Code       int64               `json:"code"`
	Valid      bool                `json:"valid"`
	Status     int                 `json:"status"`
	StatusText string              `json:"statusText"`
	RunTime    int64               `json:"runTime"`
	Body       any                 `json:"body"`
	Header     map[string][]string `json:"header"`
}

type ClientRunner struct {
	Client *resty.Client
	Script *mockscript.Runner
}

func NewClientRunner(timeout time.Duration) *ClientRunner {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &ClientRunner{
		Client: resty.New().SetTimeout(timeout),
		Script: mockscript.NewRunner(mockscript.SandboxConfig{
			Enabled: true,
			Timeout: timeout,
		}),
	}
}

func (r *ClientRunner) RunCase(ctx context.Context, baseURL string, c domain.InterfaceCase, iface domain.Interface) (RunResult, error) {
	query := caseQuery(c)
	spec := mockclient.RequestSpec{
		Method:      methodOrDefault(iface.Method),
		URL:         strings.TrimRight(baseURL, "/") + renderCasePath(iface.Path, query),
		Headers:     caseHeaders(c),
		Query:       query,
		Body:        c.ReqBodyOther,
		AfterScript: enabledScript(c),
	}
	resp, err := mockclient.Run(ctx, r.Client, r.Script, spec)
	if err != nil {
		return RunResult{}, err
	}
	valid := resp.Status >= 200 && resp.Status < 400
	return RunResult{
		ID:         c.ID,
		Name:       c.CaseName,
		Code:       0,
		Valid:      valid,
		Status:     resp.Status,
		StatusText: resp.StatusText,
		RunTime:    resp.RunTime.Milliseconds(),
		Body:       resp.Body,
		Header:     resp.Header,
	}, nil
}

func methodOrDefault(method string) string {
	if method == "" {
		return http.MethodGet
	}
	return strings.ToUpper(method)
}

func caseHeaders(c domain.InterfaceCase) map[string]string {
	out := map[string]string{}
	for _, item := range c.ReqHeaders {
		if item.Enable {
			out[item.Name] = item.Value
		}
	}
	return out
}

func caseQuery(c domain.InterfaceCase) map[string]string {
	out := map[string]string{}
	for _, item := range c.ReqQuery {
		if item.Enable {
			out[item.Name] = item.Value
		}
	}
	return out
}

func renderCasePath(path string, query map[string]string) string {
	for name, value := range query {
		escaped := url.PathEscape(value)
		path = strings.ReplaceAll(path, "{"+name+"}", escaped)
		path = strings.ReplaceAll(path, ":"+name, escaped)
	}
	return path
}

func enabledScript(c domain.InterfaceCase) string {
	if c.EnableScript {
		return c.TestScript
	}
	return ""
}
