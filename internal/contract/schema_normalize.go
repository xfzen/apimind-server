package contract

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

type SchemaStatus string

const (
	SchemaStatusValid               SchemaStatus = "valid"
	SchemaStatusInferredFromExample SchemaStatus = "inferred_from_example"
	SchemaStatusInvalid             SchemaStatus = "invalid"
)

type schemaInput struct {
	Schema  map[string]any
	Example any
}

type normalizedSchema struct {
	SchemaJSON string
	Status     SchemaStatus
	Warning    string
}

func normalizeSchemaInput(in schemaInput) (normalizedSchema, error) {
	if len(in.Schema) > 0 {
		if err := validateJSONSchemaObject(in.Schema); err != nil {
			return normalizedSchema{Status: SchemaStatusInvalid}, err
		}
		raw, err := stableJSON(in.Schema)
		if err != nil {
			return normalizedSchema{Status: SchemaStatusInvalid}, err
		}
		return normalizedSchema{SchemaJSON: raw, Status: SchemaStatusValid}, nil
	}
	if in.Example == nil {
		return normalizedSchema{}, nil
	}
	schema, warning, ok := inferSchemaFromExample(in.Example, true)
	if !ok {
		return normalizedSchema{}, nil
	}
	raw, err := stableJSON(schema)
	if err != nil {
		return normalizedSchema{Status: SchemaStatusInvalid}, err
	}
	return normalizedSchema{SchemaJSON: raw, Status: SchemaStatusInferredFromExample, Warning: warning}, nil
}

func validateJSONSchemaObject(schema map[string]any) error {
	if len(schema) == 0 {
		return nil
	}
	if !hasSchemaSignal(schema) {
		return InvalidArgument("schema must contain type, properties, items, oneOf, anyOf, allOf, or $ref")
	}
	if rawType, ok := schema["type"]; ok {
		if err := validateSchemaType(rawType); err != nil {
			return err
		}
	}
	if props, ok := schema["properties"]; ok {
		propMap, ok := props.(map[string]any)
		if !ok {
			return InvalidArgument("schema properties must be an object")
		}
		for name, raw := range propMap {
			child, ok := raw.(map[string]any)
			if !ok {
				return InvalidArgument("schema property " + name + " must be an object")
			}
			if err := validateJSONSchemaObject(child); err != nil {
				return err
			}
		}
	}
	if items, ok := schema["items"]; ok {
		switch v := items.(type) {
		case map[string]any:
			if len(v) > 0 {
				if err := validateJSONSchemaObject(v); err != nil {
					return err
				}
			}
		case []any:
			for _, item := range v {
				child, ok := item.(map[string]any)
				if !ok {
					return InvalidArgument("schema items array entries must be objects")
				}
				if err := validateJSONSchemaObject(child); err != nil {
					return err
				}
			}
		default:
			return InvalidArgument("schema items must be an object or schema array")
		}
	}
	return nil
}

func hasSchemaSignal(schema map[string]any) bool {
	for _, key := range []string{"type", "properties", "items", "oneOf", "anyOf", "allOf", "$ref"} {
		if _, ok := schema[key]; ok {
			return true
		}
	}
	return false
}

func validateSchemaType(raw any) error {
	allowed := map[string]struct{}{"object": {}, "array": {}, "string": {}, "integer": {}, "number": {}, "boolean": {}, "null": {}}
	switch v := raw.(type) {
	case string:
		if _, ok := allowed[v]; !ok {
			return InvalidArgument("unsupported schema type: " + v)
		}
	case []any:
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return InvalidArgument("schema type array entries must be strings")
			}
			if _, ok := allowed[s]; !ok {
				return InvalidArgument("unsupported schema type: " + s)
			}
		}
	default:
		return InvalidArgument("schema type must be a string or string array")
	}
	return nil
}

func inferSchemaFromExample(value any, topLevel bool) (map[string]any, string, bool) {
	switch v := value.(type) {
	case map[string]any:
		props := make(map[string]any, len(v))
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			child, warning, ok := inferSchemaFromExample(v[key], false)
			if !ok {
				child = map[string]any{"type": "string"}
				warning = "plain_text_example_not_inferred"
			}
			if warning != "" {
				child["description"] = warning
			}
			props[key] = child
		}
		return map[string]any{"type": "object", "properties": props}, "", true
	case []any:
		if len(v) == 0 {
			return map[string]any{"type": "array", "items": map[string]any{}}, "array_items_unknown", true
		}
		items, warning, ok := inferSchemaFromExample(v[0], false)
		if !ok {
			return map[string]any{"type": "array", "items": map[string]any{"type": "string"}}, "array_items_inferred_as_string", true
		}
		return map[string]any{"type": "array", "items": items}, warning, true
	case string:
		if topLevel {
			return nil, "plain_text_example_not_inferred", false
		}
		return map[string]any{"type": "string"}, "", true
	case bool:
		return map[string]any{"type": "boolean"}, "", true
	case nil:
		return map[string]any{"type": "null"}, "", true
	case float64:
		if math.Trunc(v) == v {
			return map[string]any{"type": "integer"}, "", true
		}
		return map[string]any{"type": "number"}, "", true
	case int:
		return map[string]any{"type": "integer"}, "", true
	case int64:
		return map[string]any{"type": "integer"}, "", true
	case float32:
		return map[string]any{"type": "number"}, "", true
	default:
		return nil, "", false
	}
}

func stableJSON(value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("marshal schema: %w", err)
	}
	return string(raw), nil
}
