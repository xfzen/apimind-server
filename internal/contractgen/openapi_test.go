package contractgen

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v2"
)

func TestOpenAPIGenerationIsDeterministicAndPreservesSchemas(t *testing.T) {
	root := repositoryRoot(t)
	contract, err := LoadCompatibility(filepath.Join(root, "api/compatibility/v1/routes.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	swaggerPath := filepath.Join(t.TempDir(), "swagger.json")
	swagger := `{
  "swagger": "2.0",
  "info": {"title": "fixture", "version": ""},
  "consumes": ["application/json"],
  "produces": ["application/json"],
  "paths": {
    "/api/meta/version": {"get": {
      "summary": "version", "operationId": "MetaVersion",
      "responses": {"200": {"description": "ok", "schema": {"$ref": "#/definitions/MetaVersionResp"}}}
    }},
    "/api/projects/{id}": {"post": {
      "summary": "project", "operationId": "UpdateProject",
      "parameters": [
        {"name": "id", "in": "path", "required": true, "type": "integer", "format": "int64"},
        {"name": "body", "in": "body", "required": true, "schema": {"$ref": "#/definitions/ProjectReq"}}
      ],
      "responses": {"200": {"description": "ok", "schema": {"$ref": "#/definitions/YapiResp"}}}
    }}
  },
  "definitions": {
    "MetaVersionResp": {"type": "object", "properties": {"data": {"$ref": "#/definitions/MetaVersionData"}}},
    "MetaVersionData": {"type": "object", "properties": {"version": {"type": "string"}}},
    "ProjectReq": {"type": "object", "properties": {"name": {"type": "string"}}},
    "YapiResp": {"type": "object", "properties": {"errcode": {"type": "integer", "format": "int64"}}}
  }
}`
	if err := os.WriteFile(swaggerPath, []byte(swagger), 0o600); err != nil {
		t.Fatal(err)
	}

	first, err := GenerateOpenAPI(swaggerPath, contract)
	if err != nil {
		t.Fatal(err)
	}
	second, err := GenerateOpenAPI(swaggerPath, contract)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("OpenAPI generation is not deterministic")
	}

	var document map[any]any
	if err := yaml.Unmarshal(first, &document); err != nil {
		t.Fatal(err)
	}
	if document["openapi"] != "3.0.3" {
		t.Fatalf("openapi = %v", document["openapi"])
	}
	paths := yamlObject(t, document["paths"], "paths")
	for _, path := range []string{
		"/api/meta/version",
		"/api/projects/{id}",
		"/api/user/login_by_token",
		"/api/interface/solve_conflict",
		"/mock/{project}",
		"/mock/{project}/{p1}/{p2}/{p3}/{p4}/{p5}/{p6}/{p7}/{p8}",
	} {
		if _, exists := paths[path]; !exists {
			t.Fatalf("missing OpenAPI path %s", path)
		}
	}
	if _, exists := paths["/mcp"]; exists {
		t.Fatal("MCP transport must not be included in HTTP OpenAPI")
	}

	meta := yamlObject(t, yamlObject(t, paths["/api/meta/version"], "meta path")["get"], "meta operation")
	response := yamlObject(t, yamlObject(t, meta["responses"], "meta responses")["200"], "meta 200 response")
	content := yamlObject(t, response["content"], "meta response content")
	media := yamlObject(t, content["application/json"], "meta response media")
	schema := yamlObject(t, media["schema"], "meta response schema")
	if schema["$ref"] != "#/components/schemas/MetaVersionResp" {
		t.Fatalf("meta response ref = %v", schema["$ref"])
	}

	components := yamlObject(t, document["components"], "components")
	schemas := yamlObject(t, components["schemas"], "component schemas")
	if _, exists := schemas["MetaVersionData"]; !exists {
		t.Fatal("Swagger definitions were not preserved")
	}

	for path, rawPathItem := range paths {
		pathItem := yamlObject(t, rawPathItem, "path item")
		for method, rawOperation := range pathItem {
			if method == "parameters" {
				continue
			}
			operation := yamlObject(t, rawOperation, "operation")
			for _, key := range []string{"operationId", "responses", "x-apimind-access"} {
				if _, exists := operation[key]; !exists {
					t.Fatalf("operation %v %v lacks %s", method, path, key)
				}
			}
		}
	}
}

func yamlObject(t *testing.T, value any, label string) map[any]any {
	t.Helper()
	result, ok := value.(map[any]any)
	if !ok {
		t.Fatalf("%s = %T", label, value)
	}
	return result
}
