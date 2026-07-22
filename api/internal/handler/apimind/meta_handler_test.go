package apimind

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"apimind/api/internal/svc"
	"apimind/config"
)

func TestMetaEndpointsArePublicEnvelopedAndSecretFree(t *testing.T) {
	ctx := &svc.ServiceContext{Config: config.Config{
		Mongo: config.MongoConf{URI: "mongodb://secret-user:secret-pass@database.internal/private", Database: "private"},
		Yapi:  config.YapiConf{DefaultPassword: "top-secret"},
		MCP:   config.MCPConf{Enabled: true, AuthEnabled: true, Path: "/private/mcp"},
	}}

	tests := []struct {
		path    string
		handler http.Handler
	}{
		{path: "/api/meta/version", handler: MetaVersionHandler(ctx)},
		{path: "/api/meta/capabilities", handler: MetaCapabilitiesHandler(ctx)},
		{path: "/api/meta/compatibility", handler: MetaCompatibilityHandler(ctx)},
	}
	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			test.handler.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
			}
			var envelope map[string]any
			if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
				t.Fatal(err)
			}
			for _, key := range []string{"errcode", "errmsg", "data"} {
				if _, ok := envelope[key]; !ok {
					t.Fatalf("missing envelope field %q: %v", key, envelope)
				}
			}
			serialized := strings.ToLower(recorder.Body.String())
			for _, secret := range []string{"secret-user", "secret-pass", "database.internal", "top-secret", "/private/mcp", "mongodb://"} {
				if strings.Contains(serialized, strings.ToLower(secret)) {
					t.Fatalf("response leaked %q: %s", secret, recorder.Body.String())
				}
			}
			if test.path == "/api/meta/compatibility" {
				data, ok := envelope["data"].(map[string]any)
				if !ok {
					t.Fatalf("compatibility data = %T", envelope["data"])
				}
				want := map[string]string{
					"http_api":        "yapi-http-v1",
					"mcp":             "apimind-mcp-v1",
					"database_schema": "yapi-mongo-v1",
					"storage":         "mongodb",
				}
				for key, value := range want {
					if data[key] != value {
						t.Fatalf("compatibility %s = %v, want %s", key, data[key], value)
					}
				}
				if _, exists := data["planned_storage"]; exists {
					t.Fatal("PostgreSQL roadmap must not be advertised as a runtime capability")
				}
			}
		})
	}
}
