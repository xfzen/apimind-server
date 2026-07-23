package mockclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"apimind/pkg/yapi/mockscript"
)

func TestRunnerDoWithScripts(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test") != "yes" {
			t.Fatalf("pre script header not applied: %s", r.Header.Get("X-Test"))
		}
		if r.URL.Query().Get("q") != "from-script" {
			t.Fatalf("pre script query not applied: %s", r.URL.RawQuery)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"method": r.Method,
			"ok":     true,
		})
	}))
	defer server.Close()

	got, err := Run(
		context.Background(),
		nil,
		mockscript.NewRunner(mockscript.SandboxConfig{Enabled: true, Timeout: time.Second}),
		RequestSpec{
			Method:  http.MethodGet,
			URL:     server.URL,
			Headers: map[string]string{},
			Query:   map[string]string{},
			PreScript: `
				context.headers["X-Test"] = "yes";
				context.query.q = "from-script";
			`,
			AfterScript: `
				context.status = 299;
				context.body.after = true;
			`,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != 299 {
		t.Fatalf("unexpected status: %d", got.Status)
	}
	body := got.Body.(map[string]any)
	if body["after"] != true || body["ok"] != true {
		t.Fatalf("unexpected body: %+v", body)
	}
}
