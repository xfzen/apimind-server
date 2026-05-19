package mockschema

import "testing"

func TestValidateDraft04(t *testing.T) {
	schema := []byte(`{
		"$schema":"http://json-schema.org/draft-04/schema#",
		"type":"object",
		"required":["email"],
		"properties":{
			"email":{"type":"string","format":"email"},
			"age":{"type":"integer","minimum":18}
		}
	}`)
	if err := ValidateDraft04(schema, map[string]any{"email": "a@example.com", "age": 18}); err != nil {
		t.Fatal(err)
	}
	if err := ValidateDraft04(schema, map[string]any{"email": "bad", "age": 17}); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestMockDraft04(t *testing.T) {
	got, err := MockDraft04([]byte(`{
		"type":"object",
		"properties":{
			"email":{"type":"string","format":"email"},
			"status":{"type":"string","enum":["ok","bad"]},
			"name":{"type":"string","default":"demo"},
			"items":{"type":"array","items":{"type":"integer","minimum":2}}
		}
	}`), 1)
	if err != nil {
		t.Fatal(err)
	}
	obj := got.(map[string]any)
	if obj["email"] != "mock@example.com" || obj["status"] != "ok" {
		t.Fatalf("unexpected mock object: %+v", obj)
	}
	if obj["name"] != "demo" {
		t.Fatalf("default was not used: %+v", obj)
	}
	if obj["items"].([]any)[0] != int64(2) {
		t.Fatalf("unexpected array mock: %+v", obj["items"])
	}
}

func TestMockDraft04Combiner(t *testing.T) {
	got, err := MockDraft04([]byte(`{
		"oneOf":[
			{"type":"string","default":"one"},
			{"type":"integer","default":2}
		]
	}`), 1)
	if err != nil {
		t.Fatal(err)
	}
	if got != "one" {
		t.Fatalf("unexpected oneOf mock: %+v", got)
	}

	got, err = MockDraft04([]byte(`{
		"anyOf":[
			{"type":"integer","minimum":1,"maximum":3},
			{"type":"string","default":"fallback"}
		]
	}`), 1)
	if err != nil {
		t.Fatal(err)
	}
	if got != int64(1) {
		t.Fatalf("unexpected anyOf mock: %+v", got)
	}
}
