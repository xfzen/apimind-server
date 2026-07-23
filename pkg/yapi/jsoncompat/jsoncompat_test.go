package jsoncompat

import (
	"encoding/json"
	"testing"
)

func TestParseUsesJSONNumber(t *testing.T) {
	got, err := ParseString(`{"id":9007199254740993}`)
	if err != nil {
		t.Fatal(err)
	}
	id := got.(map[string]any)["id"]
	if _, ok := id.(json.Number); !ok {
		t.Fatalf("expected json.Number, got %T", id)
	}
}

func TestParseLooseRemovesCommentsAndTrailingCommas(t *testing.T) {
	got, err := ParseLoose([]byte(`{
		// yapi mock config often keeps comments while editing
		"name": "apimind",
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.(map[string]any)["name"] != "apimind" {
		t.Fatalf("unexpected value: %+v", got)
	}
}

func TestParseRejectsMultipleValues(t *testing.T) {
	if _, err := ParseString(`{} {}`); err == nil {
		t.Fatal("expected multiple value error")
	}
}

func TestGet(t *testing.T) {
	got := Get([]byte(`{"data":{"name":"yapi"}}`), "data.name")
	if got.String() != "yapi" {
		t.Fatalf("unexpected gjson result: %s", got.String())
	}
}
