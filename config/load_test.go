package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadAppliesEnvironmentOverrides(t *testing.T) {
	path := writeConfigFixture(t)
	values := map[string]string{
		"APIMIND_MONGO_URI":            "mongodb://mongo.internal:27017",
		"APIMIND_MONGO_DATABASE":       "apimind_test",
		"APIMIND_DEFAULT_USER_ENABLED": "true",
		"APIMIND_DEFAULT_USERNAME":     "owner@example.invalid",
		"APIMIND_DEFAULT_PASSWORD":     "fixture-password",
		"APIMIND_MCP_ENABLED":          "true",
		"APIMIND_MCP_AUTH_ENABLED":     "true",
		"APIMIND_MCP_PATH":             "/contracts/mcp",
		"APIMIND_MCP_ALLOWED_ORIGINS":  "https://one.example, https://two.example",
	}

	got, err := Load(path, mapLookup(values))
	if err != nil {
		t.Fatal(err)
	}
	if got.Mongo.URI != values["APIMIND_MONGO_URI"] || got.Mongo.Database != "apimind_test" {
		t.Fatalf("Mongo override not applied: %+v", got.Mongo)
	}
	if !got.Yapi.DefaultUserEnabled || got.Yapi.DefaultUsername != "owner@example.invalid" || got.Yapi.DefaultPassword != "fixture-password" {
		t.Fatalf("default user override not applied: %+v", got.Yapi)
	}
	if !got.MCP.Enabled || !got.MCP.AuthEnabled || got.MCP.Path != "/contracts/mcp" {
		t.Fatalf("MCP override not applied: %+v", got.MCP)
	}
	if strings.Join(got.MCP.AllowedOrigins, ",") != "https://one.example,https://two.example" {
		t.Fatalf("origins = %#v", got.MCP.AllowedOrigins)
	}
}

func TestLoadRejectsEnabledDefaultUserWithoutSecret(t *testing.T) {
	_, err := Load(writeConfigFixture(t), mapLookup(map[string]string{
		"APIMIND_DEFAULT_USER_ENABLED": "true",
		"APIMIND_DEFAULT_USERNAME":     "owner@example.invalid",
	}))
	if err == nil || !strings.Contains(err.Error(), "APIMIND_DEFAULT_PASSWORD") {
		t.Fatalf("error = %v", err)
	}
}

func TestLoadRejectsInvalidBooleanOverride(t *testing.T) {
	_, err := Load(writeConfigFixture(t), mapLookup(map[string]string{
		"APIMIND_MCP_ENABLED": "sometimes",
	}))
	if err == nil || !strings.Contains(err.Error(), "APIMIND_MCP_ENABLED") {
		t.Fatalf("error = %v", err)
	}
}

func writeConfigFixture(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "apimind.yaml")
	content := `Name: apimind-test
Host: 127.0.0.1
Port: 18888
Mongo:
  URI: mongodb://127.0.0.1:27017
  Database: yapi
Yapi:
  DefaultUserEnabled: false
MCP:
  Enabled: false
  AuthEnabled: false
  Path: /mcp
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func mapLookup(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}
