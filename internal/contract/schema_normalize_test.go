package contract

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNormalizeSchemaAcceptsValidJSONSchema(t *testing.T) {
	got, err := normalizeSchemaInput(schemaInput{
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name": map[string]any{"type": "string"},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != SchemaStatusValid {
		t.Fatalf("status=%q", got.Status)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(got.SchemaJSON), &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed["type"] != "object" {
		t.Fatalf("schema not preserved: %s", got.SchemaJSON)
	}
}

func TestNormalizeSchemaRejectsExampleInSchemaField(t *testing.T) {
	_, err := normalizeSchemaInput(schemaInput{
		Schema: map[string]any{
			"name": "张三",
			"age":  float64(18),
		},
	})
	if err == nil || !strings.Contains(err.Error(), "schema must contain") {
		t.Fatalf("expected schema validation error, got %v", err)
	}
}

func TestNormalizeSchemaInfersFromExampleObject(t *testing.T) {
	got, err := normalizeSchemaInput(schemaInput{
		Example: map[string]any{
			"name":    "张三",
			"age":     float64(18),
			"enabled": true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != SchemaStatusInferredFromExample {
		t.Fatalf("status=%q", got.Status)
	}
	for _, want := range []string{`"name":{"type":"string"}`, `"age":{"type":"integer"}`, `"enabled":{"type":"boolean"}`} {
		if !strings.Contains(got.SchemaJSON, want) {
			t.Fatalf("schema missing %s in %s", want, got.SchemaJSON)
		}
	}
}

func TestNormalizeSchemaInfersNestedArray(t *testing.T) {
	got, err := normalizeSchemaInput(schemaInput{
		Example: map[string]any{
			"items": []any{
				map[string]any{"id": float64(1), "tags": []any{"a"}},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"items":{`, `"type":"array"`, `"id":{"type":"integer"}`, `"tags":{`} {
		if !strings.Contains(got.SchemaJSON, want) {
			t.Fatalf("schema missing %s in %s", want, got.SchemaJSON)
		}
	}
}

func TestNormalizeSchemaDoesNotInferPlainTextExample(t *testing.T) {
	got, err := normalizeSchemaInput(schemaInput{Example: "plain text"})
	if err != nil {
		t.Fatal(err)
	}
	if got.SchemaJSON != "" || got.Status != "" {
		t.Fatalf("plain text should not infer schema: %+v", got)
	}
}
