package mockjs

import (
	"strings"
	"testing"
)

func TestGenerateYapiMockSourceTokens(t *testing.T) {
	tokens := []string{
		"@string", "@natural", "@float", "@character", "@boolean", "@url", "@domain", "@ip",
		"@id", "@guid", "@now", "@timestamp", "@date", "@time", "@datetime", "@image",
		"@imageData", "@color", "@hex", "@rgba", "@rgb", "@hsl", "@integer", "@email",
		"@paragraph", "@sentence", "@word", "@cparagraph", "@ctitle", "@title", "@name",
		"@cname", "@cfirst", "@clast", "@first", "@last", "@csentence", "@cword", "@region",
		"@province", "@city", "@county", "@upper", "@lower", "@pick", "@shuffle", "@protocol",
	}
	g := New(1)
	for _, token := range tokens {
		got, err := g.GenerateToken(token)
		if err != nil {
			t.Fatalf("%s: %v", token, err)
		}
		if got == "" || strings.HasPrefix(got, token) {
			t.Fatalf("%s generated unresolved value %q", token, got)
		}
	}
}

func TestMockTemplateRules(t *testing.T) {
	got, err := MockTemplate(map[string]any{
		"name":    "@name",
		"items|2": []any{map[string]any{"id|+1": 1, "email": "@email"}},
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	obj := got.(map[string]any)
	items := obj["items"].([]any)
	if len(items) != 2 {
		t.Fatalf("expected repeated items, got %d", len(items))
	}
	first := items[0].(map[string]any)
	second := items[1].(map[string]any)
	if first["id"] != 1 || second["id"] != 2 {
		t.Fatalf("unexpected increment values: %+v %+v", first["id"], second["id"])
	}
	if strings.HasPrefix(first["email"].(string), "@") {
		t.Fatalf("email was not mocked: %+v", first)
	}
}
