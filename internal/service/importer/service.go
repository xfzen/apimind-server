package importer

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

type CategoryStore interface {
	ListByProject(ctx context.Context, projectID int64) ([]domain.InterfaceCategory, error)
	Create(ctx context.Context, cat *domain.InterfaceCategory) error
}

type InterfaceStore interface {
	FindByPath(ctx context.Context, projectID int64, path, method string, projection bson.M) ([]domain.Interface, error)
	Create(ctx context.Context, iface *domain.Interface) error
	Update(ctx context.Context, id int64, updateFields bson.M) error
}

type Service struct {
	Categories CategoryStore
	Interfaces InterfaceStore
}

type Input struct {
	ProjectID int64
	Type      string
	Merge     string
	UID       int64
	Content   string
}

type Result struct {
	Created int `json:"created"`
	Updated int `json:"updated"`
}

func NewService(categories CategoryStore, interfaces InterfaceStore) *Service {
	return &Service{Categories: categories, Interfaces: interfaces}
}

func (s *Service) Import(ctx context.Context, in Input) (Result, error) {
	if in.ProjectID <= 0 {
		return Result{}, errors.New("project_id 不能为空")
	}
	apis, err := parseContent(in)
	if err != nil {
		return Result{}, err
	}
	catIDs, defaultCatID, err := s.ensureCategories(ctx, in.ProjectID, in.UID, apis)
	if err != nil {
		return Result{}, err
	}
	var result Result
	for _, api := range apis {
		if strings.TrimSpace(api.Path) == "" || strings.TrimSpace(api.Title) == "" {
			continue
		}
		catID := catIDs[api.CatName]
		if catID == 0 {
			catID = defaultCatID
		}
		iface := api.toDomain(in.ProjectID, catID, in.UID)
		existing, err := s.Interfaces.FindByPath(ctx, in.ProjectID, iface.Path, iface.Method, bson.M{"_id": 1})
		if err != nil {
			return result, err
		}
		if len(existing) > 0 {
			for _, item := range existing {
				if err := s.Interfaces.Update(ctx, item.ID, interfaceFields(iface)); err != nil {
					return result, err
				}
				result.Updated++
			}
			continue
		}
		if err := s.Interfaces.Create(ctx, &iface); err != nil {
			return result, err
		}
		result.Created++
	}
	return result, nil
}

func (s *Service) ensureCategories(ctx context.Context, projectID, uid int64, apis []importAPI) (map[string]int64, int64, error) {
	cats, err := s.Categories.ListByProject(ctx, projectID)
	if err != nil {
		return nil, 0, err
	}
	byName := map[string]int64{}
	var firstID int64
	for _, cat := range cats {
		byName[cat.Name] = cat.ID
		if firstID == 0 {
			firstID = cat.ID
		}
	}
	names := map[string]bool{}
	for _, api := range apis {
		if strings.TrimSpace(api.CatName) != "" {
			names[api.CatName] = true
		}
	}
	if len(names) == 0 && firstID == 0 {
		names["默认分类"] = true
	}
	now := time.Now().Unix()
	for name := range names {
		if byName[name] != 0 {
			continue
		}
		cat := &domain.InterfaceCategory{
			Name:      name,
			ProjectID: projectID,
			Desc:      name,
			UID:       uid,
			AddTime:   now,
			UpTime:    now,
		}
		if err := s.Categories.Create(ctx, cat); err != nil {
			return nil, 0, err
		}
		byName[name] = cat.ID
		if firstID == 0 {
			firstID = cat.ID
		}
	}
	return byName, firstID, nil
}

type importAPI struct {
	Title               string                     `json:"title"`
	Path                string                     `json:"path"`
	Method              string                     `json:"method"`
	CatName             string                     `json:"catname"`
	Desc                string                     `json:"desc"`
	Markdown            string                     `json:"markdown"`
	Status              string                     `json:"status"`
	Type                string                     `json:"type"`
	QueryPath           domain.InterfaceQueryPath  `json:"query_path"`
	ReqQuery            []domain.InterfaceKeyValue `json:"req_query"`
	ReqHeaders          []domain.InterfaceKeyValue `json:"req_headers"`
	ReqParams           []domain.InterfaceSimpleParam
	ReqBodyType         string                     `json:"req_body_type"`
	ReqBodyIsJSONSchema bool                       `json:"req_body_is_json_schema"`
	ReqBodyForm         []domain.InterfaceKeyValue `json:"req_body_form"`
	ReqBodyOther        string                     `json:"req_body_other"`
	ResBodyType         string                     `json:"res_body_type"`
	ResBody             string                     `json:"res_body"`
	ResBodyIsJSONSchema bool                       `json:"res_body_is_json_schema"`
	CustomFieldValue    string                     `json:"custom_field_value"`
	APIOpened           bool                       `json:"api_opened"`
	Tag                 []string                   `json:"tag"`
}

func (api importAPI) toDomain(projectID, catID, uid int64) domain.Interface {
	now := time.Now().Unix()
	path := normalizePath(api.Path)
	method := strings.ToUpper(strings.TrimSpace(api.Method))
	if method == "" {
		method = "GET"
	}
	status := api.Status
	if status == "" {
		status = "undone"
	}
	reqBodyType := strings.ToLower(strings.TrimSpace(api.ReqBodyType))
	if reqBodyType == "" {
		reqBodyType = "json"
	}
	resBodyType := strings.ToLower(strings.TrimSpace(api.ResBodyType))
	if resBodyType == "" {
		resBodyType = "json"
	}
	queryPath := api.QueryPath
	if queryPath.Path == "" {
		queryPath.Path = path
	}
	typ := api.Type
	if typ == "" {
		typ = "static"
	}
	if len(api.ReqParams) > 0 {
		typ = "var"
	}
	return domain.Interface{
		Title:               strings.TrimSpace(api.Title),
		UID:                 uid,
		Path:                path,
		Method:              method,
		ProjectID:           projectID,
		CatID:               catID,
		Status:              status,
		Desc:                api.Desc,
		Markdown:            api.Markdown,
		AddTime:             now,
		UpTime:              now,
		Type:                typ,
		QueryPath:           queryPath,
		ReqQuery:            emptyKV(api.ReqQuery),
		ReqHeaders:          emptyKV(api.ReqHeaders),
		ReqParams:           emptyParams(api.ReqParams),
		ReqBodyType:         reqBodyType,
		ReqBodyIsJSONSchema: api.ReqBodyIsJSONSchema,
		ReqBodyForm:         emptyKV(api.ReqBodyForm),
		ReqBodyOther:        api.ReqBodyOther,
		ResBodyType:         resBodyType,
		ResBody:             api.ResBody,
		ResBodyIsJSONSchema: api.ResBodyIsJSONSchema,
		CustomFieldValue:    api.CustomFieldValue,
		APIOpened:           api.APIOpened,
		Tag:                 api.Tag,
	}
}

func interfaceFields(iface domain.Interface) bson.M {
	return bson.M{
		"title":                   iface.Title,
		"path":                    iface.Path,
		"method":                  iface.Method,
		"catid":                   iface.CatID,
		"desc":                    iface.Desc,
		"markdown":                iface.Markdown,
		"status":                  iface.Status,
		"type":                    iface.Type,
		"query_path":              iface.QueryPath,
		"req_query":               iface.ReqQuery,
		"req_headers":             iface.ReqHeaders,
		"req_params":              iface.ReqParams,
		"req_body_type":           iface.ReqBodyType,
		"req_body_is_json_schema": iface.ReqBodyIsJSONSchema,
		"req_body_form":           iface.ReqBodyForm,
		"req_body_other":          iface.ReqBodyOther,
		"res_body_type":           iface.ResBodyType,
		"res_body":                iface.ResBody,
		"res_body_is_json_schema": iface.ResBodyIsJSONSchema,
		"custom_field_value":      iface.CustomFieldValue,
		"api_opened":              iface.APIOpened,
		"tag":                     iface.Tag,
	}
}

func parseContent(in Input) ([]importAPI, error) {
	switch strings.ToLower(strings.TrimSpace(in.Type)) {
	case "json":
		return parseYapiJSON(in.Content)
	case "swagger":
		return parseSwagger(in.Content)
	default:
		return nil, errors.New("不存在的导入方式")
	}
}

func parseYapiJSON(raw string) ([]importAPI, error) {
	var cats []struct {
		Name string      `json:"name"`
		Desc string      `json:"desc"`
		List []importAPI `json:"list"`
	}
	if err := json.Unmarshal([]byte(raw), &cats); err != nil {
		return nil, err
	}
	out := make([]importAPI, 0)
	for _, cat := range cats {
		for _, api := range cat.List {
			api.CatName = cat.Name
			out = append(out, api)
		}
	}
	return out, nil
}

type swaggerDoc struct {
	BasePath string                          `json:"basePath"`
	Paths    map[string]map[string]swaggerOp `json:"paths"`
	Tags     []map[string]any                `json:"tags"`
	OpenAPI  string                          `json:"openapi"`
	Swagger  string                          `json:"swagger"`
}

type swaggerOp struct {
	Tags        []string                   `json:"tags"`
	Summary     string                     `json:"summary"`
	Description string                     `json:"description"`
	Parameters  []swaggerParam             `json:"parameters"`
	Responses   map[string]swaggerResponse `json:"responses"`
	RequestBody *openAPIRequestBody        `json:"requestBody"`
}

type swaggerParam struct {
	Name        string         `json:"name"`
	In          string         `json:"in"`
	Required    bool           `json:"required"`
	Description string         `json:"description"`
	Type        string         `json:"type"`
	Default     any            `json:"default"`
	Schema      map[string]any `json:"schema"`
}

type swaggerResponse struct {
	Schema  map[string]any                 `json:"schema"`
	Content map[string]openAPIMediaContent `json:"content"`
}

type openAPIRequestBody struct {
	Content map[string]openAPIMediaContent `json:"content"`
}

type openAPIMediaContent struct {
	Schema map[string]any `json:"schema"`
}

func parseSwagger(raw string) ([]importAPI, error) {
	var doc swaggerDoc
	if err := json.Unmarshal([]byte(raw), &doc); err != nil {
		return nil, err
	}
	out := make([]importAPI, 0)
	for path, methods := range doc.Paths {
		for method, op := range methods {
			if !isHTTPMethod(method) {
				continue
			}
			api := importAPI{
				Title:       firstNonEmpty(op.Summary, op.Description, strings.ToUpper(method)+" "+path),
				Path:        normalizePath(path),
				Method:      strings.ToUpper(method),
				CatName:     firstTag(op.Tags),
				Desc:        op.Description,
				Markdown:    op.Description,
				ReqBodyType: "json",
				ResBodyType: "json",
			}
			if api.CatName == "" {
				api.CatName = "默认分类"
			}
			for _, p := range op.Parameters {
				switch p.In {
				case "header":
					api.ReqHeaders = append(api.ReqHeaders, domain.InterfaceKeyValue{Name: p.Name, Value: anyString(p.Default), Desc: p.Description, Required: requiredString(p.Required)})
				case "query":
					api.ReqQuery = append(api.ReqQuery, domain.InterfaceKeyValue{Name: p.Name, Desc: p.Description, Required: requiredString(p.Required)})
				case "path":
					api.ReqParams = append(api.ReqParams, domain.InterfaceSimpleParam{Name: p.Name, Desc: p.Description})
				case "formData":
					api.ReqBodyType = "form"
					typ := p.Type
					if typ == "string" {
						typ = "text"
					}
					api.ReqBodyForm = append(api.ReqBodyForm, domain.InterfaceKeyValue{Name: p.Name, Type: typ, Desc: p.Description, Required: requiredString(p.Required)})
				case "body":
					api.ReqBodyType = "json"
					api.ReqBodyIsJSONSchema = true
					api.ReqBodyOther = mustJSON(p.Schema)
				}
			}
			if op.RequestBody != nil {
				if schema := firstContentSchema(op.RequestBody.Content); schema != nil {
					api.ReqBodyType = "json"
					api.ReqBodyIsJSONSchema = true
					api.ReqBodyOther = mustJSON(schema)
				}
			}
			if resp, ok := op.Responses["200"]; ok {
				schema := resp.Schema
				if schema == nil {
					schema = firstContentSchema(resp.Content)
				}
				if schema != nil {
					api.ResBodyIsJSONSchema = true
					api.ResBody = mustJSON(schema)
				}
			}
			out = append(out, api)
		}
	}
	return out, nil
}

func normalizePath(raw string) string {
	u, err := url.Parse(raw)
	if err == nil && u.Path != "" {
		raw = u.Path
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.HasPrefix(raw, "/") {
		return "/" + raw
	}
	return raw
}

func emptyKV(values []domain.InterfaceKeyValue) []domain.InterfaceKeyValue {
	if values == nil {
		return []domain.InterfaceKeyValue{}
	}
	return values
}

func emptyParams(values []domain.InterfaceSimpleParam) []domain.InterfaceSimpleParam {
	if values == nil {
		return []domain.InterfaceSimpleParam{}
	}
	return values
}

func firstTag(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	return tags[0]
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func requiredString(required bool) string {
	if required {
		return "1"
	}
	return "0"
}

func anyString(value any) string {
	if value == nil {
		return ""
	}
	if s, ok := value.(string); ok {
		return s
	}
	data, _ := json.Marshal(value)
	return string(data)
}

func mustJSON(value any) string {
	if value == nil {
		return ""
	}
	data, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(data)
}

func firstContentSchema(content map[string]openAPIMediaContent) map[string]any {
	for _, item := range content {
		if item.Schema != nil {
			return item.Schema
		}
	}
	return nil
}

func isHTTPMethod(method string) bool {
	switch strings.ToUpper(method) {
	case "GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS", "HEAD":
		return true
	default:
		return false
	}
}
