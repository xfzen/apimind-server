package contracts

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"apimind/internal/contractgen"
	contractmcp "apimind/internal/mcp"
	"gopkg.in/yaml.v2"
)

func TestRouteInventoryHasNoDuplicatesOrManualRoutes(t *testing.T) {
	root := repositoryRoot(t)
	contract, err := contractgen.LoadCompatibility(filepath.Join(root, "api/compatibility/v1/routes.yaml"))
	if err != nil {
		t.Fatal(err)
	}

	inventory := make(map[string]string)
	generatedRoutes := readFile(t, filepath.Join(root, "api/internal/handler/routes.go"))
	pattern := regexp.MustCompile(`(?s)Method:\s+http\.Method([A-Za-z]+),\s+Path:\s+"([^"]+)"`)
	for _, match := range pattern.FindAllStringSubmatch(generatedRoutes, -1) {
		addRoute(t, inventory, strings.ToUpper(match[1]), "/api"+match[2], ".api")
	}
	if len(inventory) < 100 {
		t.Fatalf("generated .api route inventory is unexpectedly small: %d", len(inventory))
	}

	for _, route := range contract.Routes {
		for _, method := range route.Methods {
			addRoute(t, inventory, method, route.Path, "compatibility")
		}
	}
	for _, path := range contract.MockFamily.Paths {
		for _, method := range contract.MockFamily.Methods {
			addRoute(t, inventory, method, path, "mock family")
		}
	}
	for _, method := range contractmcp.TransportMethods() {
		addRoute(t, inventory, method, contractmcp.DefaultPath, "MCP transport")
	}

	openAPI := readFile(t, filepath.Join(root, "api/openapi/v1/openapi.yaml"))
	var openAPIDocument map[any]any
	if err := yaml.Unmarshal([]byte(openAPI), &openAPIDocument); err != nil {
		t.Fatal(err)
	}
	openAPIPaths, ok := openAPIDocument["paths"].(map[any]any)
	if !ok {
		t.Fatalf("OpenAPI paths = %T", openAPIDocument["paths"])
	}
	if _, exists := openAPIPaths[contractmcp.DefaultPath]; exists {
		t.Fatal("MCP transport must not be present in HTTP OpenAPI")
	}

	mainSource := readFile(t, filepath.Join(root, "api/apimind.go"))
	for _, forbidden := range []string{"addManualCompatRoutes", "server.AddRoute("} {
		if strings.Contains(mainSource, forbidden) {
			t.Fatalf("api/apimind.go contains unclassified route registration %q", forbidden)
		}
	}
}

func addRoute(t *testing.T, inventory map[string]string, method, path, source string) {
	t.Helper()
	key := method + " " + path
	if previous, exists := inventory[key]; exists {
		t.Fatalf("duplicate route %s in %s and %s", key, previous, source)
	}
	inventory[key] = source
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test file")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(filename), "../.."))
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}
