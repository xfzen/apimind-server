package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"gopkg.in/yaml.v2"
)

func TestTransportContractMatchesRuntime(t *testing.T) {
	root := mcpRepositoryRoot(t)
	content, err := os.ReadFile(filepath.Join(root, "api/mcp/v1/transport.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var contract struct {
		Version string   `yaml:"version"`
		Path    string   `yaml:"path"`
		Methods []string `yaml:"methods"`
		Auth    struct {
			ProductionRequired  bool `yaml:"production_required"`
			LocalTestMayDisable bool `yaml:"local_test_may_disable"`
		} `yaml:"auth"`
		OpenAPI string `yaml:"openapi"`
	}
	if err := yaml.UnmarshalStrict(content, &contract); err != nil {
		t.Fatal(err)
	}
	if contract.Version != ContractVersion || contract.Path != DefaultPath || contract.OpenAPI != "excluded" {
		t.Fatalf("transport contract mismatch: %+v", contract)
	}
	if !contract.Auth.ProductionRequired || !contract.Auth.LocalTestMayDisable {
		t.Fatalf("transport auth policy mismatch: %+v", contract.Auth)
	}
	runtimeMethods := TransportMethods()
	if len(contract.Methods) != len(runtimeMethods) {
		t.Fatalf("transport methods = %v, runtime = %v", contract.Methods, runtimeMethods)
	}
	for index := range contract.Methods {
		if contract.Methods[index] != runtimeMethods[index] {
			t.Fatalf("transport methods = %v, runtime = %v", contract.Methods, runtimeMethods)
		}
	}
}

func TestManifestMatchesActualListTools(t *testing.T) {
	first, err := GenerateManifest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	second, err := GenerateManifest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("MCP manifest generation is not deterministic")
	}

	var manifest Manifest
	if err := json.Unmarshal(first, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Version != ContractVersion || len(manifest.Tools) == 0 {
		t.Fatalf("invalid manifest: version=%q tools=%d", manifest.Version, len(manifest.Tools))
	}
	seen := make(map[string]bool)
	for _, tool := range manifest.Tools {
		if tool.Name == "" || tool.Description == "" || len(tool.InputSchema) == 0 || len(tool.OutputSchema) == 0 {
			t.Fatalf("incomplete tool manifest entry: %+v", tool)
		}
		if seen[tool.Name] {
			t.Fatalf("duplicate tool %q", tool.Name)
		}
		seen[tool.Name] = true
	}
	for _, readOnly := range []string{"ping", "list_workspaces", "get_workspace", "list_projects", "get_project", "list_cats", "get_cat", "list_interfaces", "search_interfaces", "get_interface", "list_docs", "search_docs", "get_doc"} {
		if !manifestTool(t, manifest, readOnly).ReadOnlyHint {
			t.Fatalf("read-only tool %s lacks readOnlyHint", readOnly)
		}
	}
	for _, writes := range []string{"upsert_cat", "update_cat", "upsert_interface", "upsert_interfaces_batch", "get_doc_center", "upsert_doc"} {
		if manifestTool(t, manifest, writes).ReadOnlyHint {
			t.Fatalf("write-capable tool %s is marked read-only", writes)
		}
	}

	current, err := os.ReadFile(filepath.Join(mcpRepositoryRoot(t), "api/mcp/v1/tools.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(current, first) {
		t.Fatal("MCP tool manifest is stale; run scripts/gencontracts.sh")
	}
}

func manifestTool(t *testing.T, manifest Manifest, name string) ManifestTool {
	t.Helper()
	for _, tool := range manifest.Tools {
		if tool.Name == name {
			return tool
		}
	}
	t.Fatalf("manifest lacks tool %s", name)
	return ManifestTool{}
}

func mcpRepositoryRoot(t *testing.T) string {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test file")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(filename), "../.."))
}
