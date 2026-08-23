package ecp

import (
	"encoding/json"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestEnterpriseAuthorizationInventoryCoversEverySurface(t *testing.T) {
	inventory := AuthorizationInventory()
	for _, surface := range discoverEnterpriseSurfaces(t) {
		mapping, ok := inventory.Resolve(surface)
		if !ok {
			t.Errorf("enterprise surface has no authorization mapping: %s", surface.ID)
			continue
		}
		if mapping.PublicReason == "" && (mapping.Action == "" || mapping.ResourceType == "" || mapping.ActorSource == "" || mapping.ResourceResolver == "" || mapping.Owner == "") {
			t.Errorf("incomplete authorization mapping for %s: %+v", surface.ID, mapping)
		}
	}
}

func discoverEnterpriseSurfaces(t *testing.T) []AuthorizationSurface {
	t.Helper()
	var surfaces []AuthorizationSurface
	generated := readTestFile(t, "../../api/internal/handler/routes.go")
	for _, match := range regexp.MustCompile(`(?s)Method:\s+http\.Method(\w+),\s*Path:\s+"([^"]+)"`).FindAllStringSubmatch(generated, -1) {
		surfaces = append(surfaces, AuthorizationSurface{ID: "http:" + strings.ToUpper(match[1]) + ":/api" + match[2], Kind: "http", Method: strings.ToUpper(match[1]), Path: "/api" + match[2]})
	}
	compatibility := readTestFile(t, "../../api/internal/handler/compat_routes_gen.go")
	for _, match := range regexp.MustCompile(`Method:\s*http\.Method(\w+),\s*Path:\s*"([^"]+)"`).FindAllStringSubmatch(compatibility, -1) {
		surfaces = append(surfaces, AuthorizationSurface{ID: "http:" + strings.ToUpper(match[1]) + ":" + match[2], Kind: "http", Method: strings.ToUpper(match[1]), Path: match[2]})
	}
	var manifest struct {
		Tools []struct {
			Name     string `json:"name"`
			ReadOnly bool   `json:"readOnlyHint"`
		} `json:"tools"`
	}
	if err := json.Unmarshal([]byte(readTestFile(t, "../../api/mcp/v1/tools.json")), &manifest); err != nil {
		t.Fatal(err)
	}
	for _, tool := range manifest.Tools {
		surfaces = append(surfaces, AuthorizationSurface{ID: "mcp:" + tool.Name, Kind: "mcp", Name: tool.Name, ReadOnly: tool.ReadOnly})
	}
	for _, name := range []string{"mock.execute", "import.openapi", "export.project", "background.audit_flush", "background.lifecycle_poll", "background.projection_dispatch"} {
		surfaces = append(surfaces, AuthorizationSurface{ID: "operation:" + name, Kind: "operation", Name: name})
	}
	sort.Slice(surfaces, func(i, j int) bool { return surfaces[i].ID < surfaces[j].ID })
	return surfaces
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	value, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(value)
}
