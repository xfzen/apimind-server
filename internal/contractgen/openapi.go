package contractgen

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v2"
)

type openAPIOperation struct {
	Method      string
	Path        string
	OperationID string
	Summary     string
	Access      string
}

func GenerateOpenAPI(swaggerPath string, contract Compatibility) ([]byte, error) {
	if err := contract.Validate(); err != nil {
		return nil, err
	}
	content, err := os.ReadFile(swaggerPath)
	if err != nil {
		return nil, fmt.Errorf("read Swagger 2 document: %w", err)
	}
	var swagger map[string]any
	if err := json.Unmarshal(content, &swagger); err != nil {
		return nil, fmt.Errorf("decode Swagger 2 document: %w", err)
	}
	if swagger["swagger"] != "2.0" {
		return nil, fmt.Errorf("expected Swagger 2.0 input, got %v", swagger["swagger"])
	}

	paths, ok := object(swagger["paths"])
	if !ok || len(paths) == 0 {
		return nil, fmt.Errorf("Swagger 2 document has no paths")
	}
	convertedPaths := make(map[string]any, len(paths))
	seenIDs := make(map[string]bool)
	for path, rawPathItem := range paths {
		pathItem, ok := object(rawPathItem)
		if !ok {
			return nil, fmt.Errorf("Swagger path %s is not an object", path)
		}
		converted, err := convertPathItem(path, pathItem, swagger, seenIDs)
		if err != nil {
			return nil, err
		}
		convertedPaths[normalizeOpenAPIPath(path)] = converted
	}

	for _, operation := range compatibilityOperations(contract) {
		pathItem, _ := object(convertedPaths[operation.Path])
		if pathItem == nil {
			pathItem = make(map[string]any)
			convertedPaths[operation.Path] = pathItem
		}
		method := strings.ToLower(operation.Method)
		if _, duplicate := pathItem[method]; duplicate {
			return nil, fmt.Errorf("duplicate OpenAPI operation route %s %s", operation.Method, operation.Path)
		}
		if seenIDs[operation.OperationID] {
			return nil, fmt.Errorf("duplicate OpenAPI operationId %s", operation.OperationID)
		}
		seenIDs[operation.OperationID] = true
		pathItem[method] = compatibilityOperation(operation)
	}

	info, _ := object(rewriteRefs(swagger["info"]))
	if info == nil {
		info = make(map[string]any)
	}
	info["title"] = "ApiMind Server HTTP API"
	info["version"] = "v1"
	info["description"] = "Generated from goctl Swagger output and the versioned YApi compatibility contract."

	components := make(map[string]any)
	if definitions, ok := object(rewriteRefs(swagger["definitions"])); ok {
		components["schemas"] = definitions
	}
	if securityDefinitions, ok := object(swagger["securityDefinitions"]); ok {
		components["securitySchemes"] = convertSecuritySchemes(securityDefinitions)
	}

	document := map[string]any{
		"openapi":    "3.0.3",
		"info":       info,
		"paths":      convertedPaths,
		"components": components,
	}
	if tags, exists := swagger["tags"]; exists {
		document["tags"] = rewriteRefs(tags)
	}
	if security, exists := swagger["security"]; exists {
		document["security"] = rewriteRefs(security)
	}

	encoded, err := yaml.Marshal(orderedYAML(document))
	if err != nil {
		return nil, fmt.Errorf("encode OpenAPI: %w", err)
	}
	return encoded, nil
}

func convertPathItem(path string, input map[string]any, swagger map[string]any, seenIDs map[string]bool) (map[string]any, error) {
	output := make(map[string]any)
	for key, value := range input {
		method := strings.ToUpper(key)
		if !validHTTPMethod(method) {
			if key == "parameters" {
				output[key] = rewriteRefs(value)
			}
			continue
		}
		operation, ok := object(value)
		if !ok {
			return nil, fmt.Errorf("Swagger operation %s %s is not an object", method, path)
		}
		converted, operationID, err := convertOperation(path, operation, swagger)
		if err != nil {
			return nil, fmt.Errorf("convert Swagger operation %s %s: %w", method, path, err)
		}
		if seenIDs[operationID] {
			return nil, fmt.Errorf("duplicate OpenAPI operationId %s", operationID)
		}
		seenIDs[operationID] = true
		output[strings.ToLower(method)] = converted
	}
	return output, nil
}

func convertOperation(path string, input map[string]any, swagger map[string]any) (map[string]any, string, error) {
	operationID, _ := input["operationId"].(string)
	if operationID == "" {
		return nil, "", fmt.Errorf("operationId is required")
	}
	output := make(map[string]any)
	for _, key := range []string{"summary", "description", "operationId", "tags", "deprecated", "security", "externalDocs"} {
		if value, exists := input[key]; exists {
			output[key] = rewriteRefs(value)
		}
	}
	if path == "/api/ping" || strings.HasPrefix(path, "/api/meta/") {
		output["x-apimind-access"] = "public"
	} else {
		output["x-apimind-access"] = "handler-defined"
	}

	consumes := mediaTypes(input["consumes"], swagger["consumes"], "application/json")
	produces := mediaTypes(input["produces"], swagger["produces"], "application/json")
	parameters, requestBody, err := convertParameters(input["parameters"], consumes)
	if err != nil {
		return nil, "", err
	}
	if len(parameters) > 0 {
		output["parameters"] = parameters
	}
	if requestBody != nil {
		output["requestBody"] = requestBody
	}
	responses, err := convertResponses(input["responses"], produces)
	if err != nil {
		return nil, "", err
	}
	output["responses"] = responses
	return output, operationID, nil
}

func convertParameters(raw any, consumes []string) ([]any, map[string]any, error) {
	items, _ := raw.([]any)
	var parameters []any
	var bodySchema any
	formProperties := make(map[string]any)
	var formRequired []string
	for _, item := range items {
		parameter, ok := object(item)
		if !ok {
			return nil, nil, fmt.Errorf("parameter is not an object")
		}
		location, _ := parameter["in"].(string)
		switch location {
		case "body":
			bodySchema = rewriteRefs(parameter["schema"])
		case "formData":
			name, _ := parameter["name"].(string)
			if name == "" {
				return nil, nil, fmt.Errorf("formData parameter has no name")
			}
			formProperties[name] = parameterSchema(parameter, true)
			if required, _ := parameter["required"].(bool); required {
				formRequired = append(formRequired, name)
			}
		default:
			converted := make(map[string]any)
			for _, key := range []string{"name", "in", "description", "required", "allowEmptyValue"} {
				if value, exists := parameter[key]; exists {
					converted[key] = value
				}
			}
			converted["schema"] = parameterSchema(parameter, false)
			parameters = append(parameters, converted)
		}
	}

	if bodySchema != nil && len(formProperties) > 0 {
		return nil, nil, fmt.Errorf("operation mixes body and formData parameters")
	}
	var requestBody map[string]any
	if bodySchema != nil {
		requestBody = requestBodyFor(bodySchema, consumes, true)
	} else if len(formProperties) > 0 {
		schema := map[string]any{"type": "object", "properties": formProperties}
		if len(formRequired) > 0 {
			sort.Strings(formRequired)
			schema["required"] = formRequired
		}
		requestBody = requestBodyFor(schema, consumes, true)
	}
	return parameters, requestBody, nil
}

func parameterSchema(parameter map[string]any, formData bool) map[string]any {
	schema := make(map[string]any)
	for _, key := range []string{"type", "format", "items", "enum", "default", "minimum", "maximum", "minLength", "maxLength", "pattern"} {
		if value, exists := parameter[key]; exists {
			schema[key] = rewriteRefs(value)
		}
	}
	if formData && schema["type"] == "file" {
		schema["type"] = "string"
		schema["format"] = "binary"
	}
	return schema
}

func requestBodyFor(schema any, mediaTypes []string, required bool) map[string]any {
	content := make(map[string]any, len(mediaTypes))
	for _, mediaType := range mediaTypes {
		content[mediaType] = map[string]any{"schema": schema}
	}
	return map[string]any{"required": required, "content": content}
}

func convertResponses(raw any, produces []string) (map[string]any, error) {
	responses, ok := object(raw)
	if !ok || len(responses) == 0 {
		return nil, fmt.Errorf("responses are required")
	}
	output := make(map[string]any, len(responses))
	for status, rawResponse := range responses {
		response, ok := object(rawResponse)
		if !ok {
			return nil, fmt.Errorf("response %s is not an object", status)
		}
		converted := make(map[string]any)
		if description, exists := response["description"]; exists {
			converted["description"] = description
		} else {
			converted["description"] = "Response"
		}
		if schema, exists := response["schema"]; exists {
			content := make(map[string]any, len(produces))
			for _, mediaType := range produces {
				content[mediaType] = map[string]any{"schema": rewriteRefs(schema)}
			}
			converted["content"] = content
		}
		if headers, exists := response["headers"]; exists {
			converted["headers"] = rewriteRefs(headers)
		}
		output[status] = converted
	}
	return output, nil
}

func compatibilityOperations(contract Compatibility) []openAPIOperation {
	var operations []openAPIOperation
	for _, route := range contract.Routes {
		if route.OpenAPI != "include" {
			continue
		}
		for _, method := range route.Methods {
			operations = append(operations, openAPIOperation{
				Method: method, Path: normalizeOpenAPIPath(route.Path),
				OperationID: operationIdentifier("compat", route.ID, method),
				Summary:     "YApi compatibility route " + route.ID, Access: accessLabel(route.Public),
			})
		}
	}
	if contract.MockFamily.OpenAPI == "include" {
		for pathIndex, path := range contract.MockFamily.Paths {
			for _, method := range contract.MockFamily.Methods {
				operations = append(operations, openAPIOperation{
					Method: method, Path: normalizeOpenAPIPath(path),
					OperationID: operationIdentifier("mock", strconv.Itoa(pathIndex+1), method),
					Summary:     "YApi-compatible mock request", Access: accessLabel(contract.MockFamily.Public),
				})
			}
		}
	}
	sort.Slice(operations, func(i, j int) bool {
		if operations[i].Path != operations[j].Path {
			return operations[i].Path < operations[j].Path
		}
		return methodRank(operations[i].Method) < methodRank(operations[j].Method)
	})
	return operations
}

func compatibilityOperation(operation openAPIOperation) map[string]any {
	result := map[string]any{
		"operationId":      operation.OperationID,
		"summary":          operation.Summary,
		"x-apimind-access": operation.Access,
		"responses": map[string]any{
			"200": map[string]any{
				"description": "YApi-compatible response",
				"content": map[string]any{
					"application/json": map[string]any{
						"schema": map[string]any{"$ref": "#/components/schemas/YapiResp"},
					},
				},
			},
		},
	}
	parameters := pathParameters(operation.Path)
	if len(parameters) > 0 {
		result["parameters"] = parameters
	}
	return result
}

func pathParameters(path string) []any {
	var parameters []any
	for _, part := range strings.Split(path, "/") {
		if len(part) < 3 || part[0] != '{' || part[len(part)-1] != '}' {
			continue
		}
		parameters = append(parameters, map[string]any{
			"name": part[1 : len(part)-1], "in": "path", "required": true,
			"schema": map[string]any{"type": "string"},
		})
	}
	return parameters
}

func mediaTypes(primary, fallback any, defaultValue string) []string {
	for _, candidate := range []any{primary, fallback} {
		if values, ok := candidate.([]any); ok && len(values) > 0 {
			result := make([]string, 0, len(values))
			for _, value := range values {
				if text, ok := value.(string); ok && text != "" {
					result = append(result, text)
				}
			}
			if len(result) > 0 {
				return result
			}
		}
	}
	return []string{defaultValue}
}

func convertSecuritySchemes(input map[string]any) map[string]any {
	output := make(map[string]any, len(input))
	for name, rawScheme := range input {
		scheme, _ := object(rewriteRefs(rawScheme))
		if scheme["type"] == "basic" {
			scheme["type"] = "http"
			scheme["scheme"] = "basic"
		}
		output[name] = scheme
	}
	return output
}

func rewriteRefs(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		output := make(map[string]any, len(typed))
		for key, child := range typed {
			if key == "$ref" {
				if reference, ok := child.(string); ok {
					child = strings.Replace(reference, "#/definitions/", "#/components/schemas/", 1)
				}
			}
			output[key] = rewriteRefs(child)
		}
		return output
	case []any:
		output := make([]any, len(typed))
		for index, child := range typed {
			output[index] = rewriteRefs(child)
		}
		return output
	default:
		return value
	}
}

func object(value any) (map[string]any, bool) {
	result, ok := value.(map[string]any)
	return result, ok
}

func orderedYAML(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		keys := make([]string, 0, len(typed))
		for key := range typed {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		result := make(yaml.MapSlice, 0, len(keys))
		for _, key := range keys {
			result = append(result, yaml.MapItem{Key: key, Value: orderedYAML(typed[key])})
		}
		return result
	case []any:
		result := make([]any, len(typed))
		for index, child := range typed {
			result[index] = orderedYAML(child)
		}
		return result
	case []string:
		result := make([]any, len(typed))
		for index, child := range typed {
			result[index] = child
		}
		return result
	default:
		return value
	}
}

func normalizeOpenAPIPath(path string) string {
	parts := strings.Split(path, "/")
	for index, part := range parts {
		if strings.HasPrefix(part, ":") {
			parts[index] = "{" + strings.TrimPrefix(part, ":") + "}"
		}
	}
	return strings.Join(parts, "/")
}

func operationIdentifier(parts ...string) string {
	joined := strings.Join(parts, "_")
	var builder strings.Builder
	lastUnderscore := false
	for _, character := range joined {
		valid := character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9'
		if valid {
			builder.WriteRune(character)
			lastUnderscore = false
		} else if !lastUnderscore {
			builder.WriteByte('_')
			lastUnderscore = true
		}
	}
	return strings.Trim(builder.String(), "_")
}

func accessLabel(public bool) string {
	if public {
		return "public"
	}
	return "authenticated"
}

func methodRank(method string) int {
	order := map[string]int{"GET": 0, "POST": 1, "PUT": 2, "PATCH": 3, "DELETE": 4, "OPTIONS": 5, "HEAD": 6}
	return order[method]
}
