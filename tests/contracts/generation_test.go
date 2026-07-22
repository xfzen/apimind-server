package contracts

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"apimind/internal/contractgen"
)

func TestContractSnapshotsMatchDeterministicGenerators(t *testing.T) {
	root := repositoryRoot(t)
	contract, err := contractgen.LoadCompatibility(filepath.Join(root, "api/compatibility/v1/routes.yaml"))
	if err != nil {
		t.Fatal(err)
	}

	compatFirst, err := contractgen.GenerateCompatibility(contract)
	if err != nil {
		t.Fatal(err)
	}
	compatSecond, err := contractgen.GenerateCompatibility(contract)
	if err != nil {
		t.Fatal(err)
	}
	assertGeneratedFile(t, filepath.Join(root, "api/internal/handler/compat_routes_gen.go"), compatFirst, compatSecond)

	swaggerDir := t.TempDir()
	command := exec.Command(
		"goctl", "api", "plugin",
		"-plugin", `goctl-swagger="swagger -filename apimind.swagger.json"`,
		"-api", "docs/apimind.api",
		"-dir", swaggerDir,
	)
	command.Dir = root
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generate Swagger 2 input: %v\n%s", err, output)
	}
	swaggerPath := filepath.Join(swaggerDir, "apimind.swagger.json")
	openAPIFirst, err := contractgen.GenerateOpenAPI(swaggerPath, contract)
	if err != nil {
		t.Fatal(err)
	}
	openAPISecond, err := contractgen.GenerateOpenAPI(swaggerPath, contract)
	if err != nil {
		t.Fatal(err)
	}
	assertGeneratedFile(t, filepath.Join(root, "api/openapi/v1/openapi.yaml"), openAPIFirst, openAPISecond)
}

func TestContractGenerationScriptRunsSourcesInOrder(t *testing.T) {
	script := readFile(t, filepath.Join(repositoryRoot(t), "scripts/gencontracts.sh"))
	apiIndex := strings.Index(script, "./scripts/genapi.sh")
	compatIndex := strings.Index(script, "contractgen compat")
	openAPIIndex := strings.Index(script, "contractgen openapi")
	mcpIndex := strings.Index(script, "contractgen mcp")
	if apiIndex < 0 || compatIndex <= apiIndex || openAPIIndex <= compatIndex || mcpIndex <= openAPIIndex {
		t.Fatalf("contract generation order is invalid: %s", script)
	}
}

func assertGeneratedFile(t *testing.T, path string, first, second []byte) {
	t.Helper()
	if !bytes.Equal(first, second) {
		t.Fatalf("generation is not deterministic for %s", path)
	}
	current, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(current, first) {
		t.Fatalf("generated file is stale: %s", path)
	}
}
