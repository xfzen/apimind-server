package svc

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	ecpintegration "apimind/internal/ecp"
)

const maxAuthorizationRequestBody = 2 << 20

func (s *ServiceContext) ResolveHTTPResource(ctx context.Context, mapping ecpintegration.AuthorizationMapping, request *http.Request) (ecpintegration.Resource, error) {
	if s == nil || request == nil {
		return ecpintegration.Resource{}, ecpintegration.ErrResourceNotFound
	}
	values, err := authorizationRequestValues(request)
	if err != nil {
		return ecpintegration.Resource{}, err
	}
	switch mapping.ResourceResolver {
	case "application_instance":
		return ecpintegration.Resource{Type: "instance", ID: s.Config.Enterprise.InstanceID, Version: 1}, nil
	case "workspace_request":
		return s.resolveWorkspaceResource(ctx, firstInt(values, "groupid", "workspaceid", "id", "typeid"))
	case "project_request":
		return s.resolveProjectResource(ctx, firstInt(values, "projectid", "pid", "id", "typeid"))
	case "legacy_token_project":
		if projectID := firstInt(values, "projectid", "pid", "id"); projectID > 0 {
			return s.resolveProjectResource(ctx, projectID)
		}
		if s.Tokens != nil {
			projectID, tokenErr := s.Tokens.FindProjectIDByToken(ctx, firstString(values, "token"))
			if tokenErr != nil {
				return ecpintegration.Resource{}, tokenErr
			}
			return s.resolveProjectResource(ctx, projectID)
		}
		return ecpintegration.Resource{}, ecpintegration.ErrResourceNotFound
	case "project_from_interface_request":
		return s.resolveInterfaceRoot(ctx, request.URL.Path, values)
	case "project_from_document_request":
		return s.resolveDocumentRoot(ctx, values)
	case "project_from_collection_request":
		return s.resolveCollectionRoot(ctx, request.URL.Path, values)
	case "project_from_mock_request":
		return s.resolveAdvancedMockRoot(ctx, values)
	case "mock_path_project":
		return s.resolveProjectResource(ctx, mockPathProjectID(request.URL.Path))
	case "log_resource_request":
		return s.resolveLogRoot(ctx, values)
	default:
		return ecpintegration.Resource{}, ecpintegration.ErrResourceNotFound
	}
}

func mockPathProjectID(path string) int64 {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 || parts[0] != "mock" {
		return 0
	}
	value, _ := strconv.ParseInt(parts[1], 10, 64)
	return value
}

func (s *ServiceContext) resolveWorkspaceResource(ctx context.Context, id int64) (ecpintegration.Resource, error) {
	if id <= 0 || s.Groups == nil {
		return ecpintegration.Resource{}, ecpintegration.ErrResourceNotFound
	}
	value, err := s.Groups.Get(ctx, id)
	if err != nil {
		return ecpintegration.Resource{}, err
	}
	if value == nil {
		return ecpintegration.Resource{}, ecpintegration.ErrResourceNotFound
	}
	return ecpintegration.Resource{Type: "workspace", ID: strconv.FormatInt(value.ID, 10), Version: authorizationResourceVersion(value.AddTime, value.UpTime)}, nil
}

func (s *ServiceContext) resolveProjectResource(ctx context.Context, id int64) (ecpintegration.Resource, error) {
	if id <= 0 || s.Projects == nil {
		return ecpintegration.Resource{}, ecpintegration.ErrResourceNotFound
	}
	value, err := s.Projects.Get(ctx, id)
	if err != nil {
		return ecpintegration.Resource{}, err
	}
	if value == nil {
		return ecpintegration.Resource{}, ecpintegration.ErrResourceNotFound
	}
	parent := ecpintegration.Resource{Type: "workspace", ID: strconv.FormatInt(value.GroupID, 10)}
	return ecpintegration.Resource{Type: "project", ID: strconv.FormatInt(value.ID, 10), Version: authorizationResourceVersion(value.AddTime, value.UpTime), Parent: &parent}, nil
}

func (s *ServiceContext) resolveInterfaceRoot(ctx context.Context, path string, values map[string][]string) (ecpintegration.Resource, error) {
	if projectID := firstInt(values, "projectid"); projectID > 0 {
		return s.resolveProjectResource(ctx, projectID)
	}
	if interfaceID := firstInt(values, "interfaceid", "interface_id", "id"); interfaceID > 0 && s.Interfaces != nil {
		value, err := s.Interfaces.Get(ctx, interfaceID)
		if err != nil {
			return ecpintegration.Resource{}, err
		}
		if value != nil {
			return s.resolveProjectResource(ctx, value.ProjectID)
		}
	}
	if categoryID := firstInt(values, "catid", "categoryid"); categoryID > 0 && s.Categories != nil {
		value, err := s.Categories.Get(ctx, categoryID)
		if err != nil {
			return ecpintegration.Resource{}, err
		}
		if value != nil {
			return s.resolveProjectResource(ctx, value.ProjectID)
		}
	}
	_ = path
	return ecpintegration.Resource{}, ecpintegration.ErrResourceNotFound
}

func (s *ServiceContext) resolveDocumentRoot(ctx context.Context, values map[string][]string) (ecpintegration.Resource, error) {
	if projectID := firstInt(values, "projectid"); projectID > 0 {
		return s.resolveProjectResource(ctx, projectID)
	}
	if docID := firstInt(values, "docid", "id"); docID > 0 && s.Docs != nil {
		value, err := s.Docs.Get(ctx, docID)
		if err != nil {
			return ecpintegration.Resource{}, err
		}
		if value != nil {
			if value.ProjectID > 0 {
				return s.resolveProjectResource(ctx, value.ProjectID)
			}
			return s.resolveWorkspaceResource(ctx, value.WorkspaceID)
		}
	}
	return s.resolveWorkspaceResource(ctx, firstInt(values, "workspaceid", "groupid"))
}

func (s *ServiceContext) resolveCollectionRoot(ctx context.Context, path string, values map[string][]string) (ecpintegration.Resource, error) {
	if projectID := firstInt(values, "projectid"); projectID > 0 {
		return s.resolveProjectResource(ctx, projectID)
	}
	if strings.Contains(path, "case") {
		if caseID := firstInt(values, "caseid", "id"); caseID > 0 && s.Cases != nil {
			value, err := s.Cases.Get(ctx, caseID)
			if err != nil {
				return ecpintegration.Resource{}, err
			}
			if value != nil {
				return s.resolveProjectResource(ctx, value.ProjectID)
			}
		}
	}
	if collectionID := firstInt(values, "colid", "collectionid", "id"); collectionID > 0 && s.Collections != nil {
		value, err := s.Collections.Get(ctx, collectionID)
		if err != nil {
			return ecpintegration.Resource{}, err
		}
		if value != nil {
			return s.resolveProjectResource(ctx, value.ProjectID)
		}
	}
	if interfaceID := firstInt(values, "interfaceid"); interfaceID > 0 && s.Interfaces != nil {
		value, err := s.Interfaces.Get(ctx, interfaceID)
		if err != nil {
			return ecpintegration.Resource{}, err
		}
		if value != nil {
			return s.resolveProjectResource(ctx, value.ProjectID)
		}
	}
	return ecpintegration.Resource{}, ecpintegration.ErrResourceNotFound
}

func (s *ServiceContext) resolveAdvancedMockRoot(ctx context.Context, values map[string][]string) (ecpintegration.Resource, error) {
	if projectID := firstInt(values, "projectid"); projectID > 0 {
		return s.resolveProjectResource(ctx, projectID)
	}
	if interfaceID := firstInt(values, "interfaceid", "id"); interfaceID > 0 && s.Interfaces != nil {
		value, err := s.Interfaces.Get(ctx, interfaceID)
		if err != nil {
			return ecpintegration.Resource{}, err
		}
		if value != nil {
			return s.resolveProjectResource(ctx, value.ProjectID)
		}
	}
	if caseID := firstInt(values, "caseid"); caseID > 0 && s.AdvancedMockCases != nil {
		value, err := s.AdvancedMockCases.Get(ctx, caseID)
		if err != nil {
			return ecpintegration.Resource{}, err
		}
		if value != nil {
			return s.resolveProjectResource(ctx, value.ProjectID)
		}
	}
	return ecpintegration.Resource{}, ecpintegration.ErrResourceNotFound
}

func (s *ServiceContext) resolveLogRoot(ctx context.Context, values map[string][]string) (ecpintegration.Resource, error) {
	typeName := strings.ToLower(firstString(values, "type"))
	id := firstInt(values, "typeid", "projectid", "id")
	switch typeName {
	case "group", "workspace":
		return s.resolveWorkspaceResource(ctx, id)
	case "interface":
		return s.resolveInterfaceRoot(ctx, "", map[string][]string{"id": {strconv.FormatInt(id, 10)}})
	default:
		return s.resolveProjectResource(ctx, id)
	}
}

func authorizationRequestValues(request *http.Request) (map[string][]string, error) {
	values := make(map[string][]string)
	for key, entries := range request.URL.Query() {
		for _, value := range entries {
			addAuthorizationValue(values, key, value)
		}
	}
	mediaType, _, _ := mime.ParseMediaType(request.Header.Get("Content-Type"))
	if mediaType == "application/json" && request.Body != nil {
		body, err := io.ReadAll(io.LimitReader(request.Body, maxAuthorizationRequestBody+1))
		if err != nil || len(body) > maxAuthorizationRequestBody {
			return nil, ecpintegration.ErrResourceNotFound
		}
		request.Body = io.NopCloser(bytes.NewReader(body))
		if len(bytes.TrimSpace(body)) > 0 {
			var decoded any
			if err := json.Unmarshal(body, &decoded); err != nil {
				return nil, err
			}
			flattenAuthorizationValues(values, "", decoded)
		}
	} else if mediaType == "application/x-www-form-urlencoded" {
		if err := request.ParseForm(); err != nil {
			return nil, err
		}
		for key, entries := range request.PostForm {
			for _, value := range entries {
				addAuthorizationValue(values, key, value)
			}
		}
	}
	return values, nil
}

func flattenAuthorizationValues(values map[string][]string, key string, value any) {
	switch typed := value.(type) {
	case map[string]any:
		for childKey, child := range typed {
			flattenAuthorizationValues(values, childKey, child)
		}
	case []any:
		for _, child := range typed {
			flattenAuthorizationValues(values, key, child)
		}
	case string:
		addAuthorizationValue(values, key, typed)
	case float64:
		addAuthorizationValue(values, key, strconv.FormatInt(int64(typed), 10))
	case json.Number:
		addAuthorizationValue(values, key, typed.String())
	}
}

func addAuthorizationValue(values map[string][]string, key, value string) {
	key = normalizeAuthorizationKey(key)
	if key != "" && strings.TrimSpace(value) != "" {
		values[key] = append(values[key], strings.TrimSpace(value))
	}
}

func normalizeAuthorizationKey(value string) string {
	return strings.NewReplacer("_", "", "-", "").Replace(strings.ToLower(strings.TrimSpace(value)))
}

func firstString(values map[string][]string, keys ...string) string {
	for _, key := range keys {
		entries := values[normalizeAuthorizationKey(key)]
		if len(entries) > 0 {
			return entries[0]
		}
	}
	return ""
}

func firstInt(values map[string][]string, keys ...string) int64 {
	value, _ := strconv.ParseInt(firstString(values, keys...), 10, 64)
	return value
}

func authorizationResourceVersion(createdAt, updatedAt int64) uint64 {
	if updatedAt > createdAt && updatedAt > 0 {
		return uint64(updatedAt)
	}
	if createdAt > 0 {
		return uint64(createdAt)
	}
	return 1
}
