package mockschema

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

func ValidateDraft04(schemaJSON []byte, body any) error {
	var schema any
	if err := json.Unmarshal(schemaJSON, &schema); err != nil {
		return err
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft4)
	c.AssertFormat()
	if err := c.AddResource("schema.json", schema); err != nil {
		return err
	}
	compiled, err := c.Compile("schema.json")
	if err != nil {
		return err
	}
	return compiled.Validate(body)
}

func MockDraft04(schemaJSON []byte, seed int64) (any, error) {
	var schema map[string]any
	if err := json.Unmarshal(schemaJSON, &schema); err != nil {
		return nil, err
	}
	return mockValue(schema)
}

func mockValue(schema map[string]any) (any, error) {
	if v, ok := schema["default"]; ok {
		return v, nil
	}
	if values, ok := schema["enum"].([]any); ok && len(values) > 0 {
		return values[0], nil
	}
	if oneOf, ok := schema["oneOf"].([]any); ok && len(oneOf) > 0 {
		return mockFromAnySchema(oneOf[0])
	}
	if anyOf, ok := schema["anyOf"].([]any); ok && len(anyOf) > 0 {
		return mockFromAnySchema(anyOf[0])
	}

	switch schemaType(schema["type"]) {
	case "object":
		props, _ := schema["properties"].(map[string]any)
		out := make(map[string]any, len(props))
		for name, prop := range props {
			mocked, err := mockFromAnySchema(prop)
			if err != nil {
				return nil, err
			}
			out[name] = mocked
		}
		return out, nil
	case "array":
		itemSchema, ok := schema["items"].(map[string]any)
		if !ok {
			return []any{}, nil
		}
		item, err := mockValue(itemSchema)
		if err != nil {
			return nil, err
		}
		return []any{item}, nil
	case "integer":
		return int64(boundNumber(schema, 1)), nil
	case "number":
		return boundNumber(schema, 1.5), nil
	case "boolean":
		return true, nil
	case "string":
		return mockString(schema), nil
	case "":
		if _, ok := schema["properties"]; ok {
			return mockValue(withType(schema, "object"))
		}
		return nil, nil
	default:
		return nil, fmt.Errorf("mockschema: unsupported type %q", schemaType(schema["type"]))
	}
}

func mockFromAnySchema(v any) (any, error) {
	schema, ok := v.(map[string]any)
	if !ok {
		return nil, errors.New("mockschema: nested schema is not an object")
	}
	return mockValue(schema)
}

func mockString(schema map[string]any) string {
	switch strings.ToLower(asString(schema["format"])) {
	case "email":
		return "mock@example.com"
	case "date-time":
		return "2026-01-01T00:00:00Z"
	case "date":
		return "2026-01-01"
	case "uri", "url":
		return "https://example.com"
	default:
		if min := int(boundNumber(map[string]any{"minimum": schema["minLength"]}, 6)); min > 6 {
			return strings.Repeat("a", min)
		}
		return "mock"
	}
}

func schemaType(v any) string {
	switch t := v.(type) {
	case string:
		return strings.ToLower(t)
	case []any:
		if len(t) > 0 {
			return schemaType(t[0])
		}
	}
	return ""
}

func boundNumber(schema map[string]any, fallback float64) float64 {
	min := toFloat(schema["minimum"], math.NaN())
	max := toFloat(schema["maximum"], math.NaN())
	if !math.IsNaN(min) {
		fallback = min
	}
	if !math.IsNaN(max) && fallback > max {
		fallback = max
	}
	return fallback
}

func toFloat(v any, fallback float64) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case json.Number:
		f, err := n.Float64()
		if err == nil {
			return f
		}
	}
	return fallback
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

func withType(schema map[string]any, typ string) map[string]any {
	out := make(map[string]any, len(schema)+1)
	for k, v := range schema {
		out[k] = v
	}
	out["type"] = typ
	return out
}
