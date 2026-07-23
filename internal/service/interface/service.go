package iface

import (
	"context"
	"net/url"
	"regexp"
	"strings"
	"time"

	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

var yapiPathPattern = regexp.MustCompile(`^/[a-zA-Z0-9\-/_:!\.\{\}=]*$`)

type InterfaceRepository interface {
	Create(ctx context.Context, iface *domain.Interface) error
	Get(ctx context.Context, id int64) (*domain.Interface, error)
	FindByPath(ctx context.Context, projectID int64, path, method string, projection bson.M) ([]domain.Interface, error)
	ListByProjectWithPage(ctx context.Context, projectID, page, limit int64) ([]domain.Interface, error)
	ListByCategoryWithPage(ctx context.Context, catID, page, limit int64) ([]domain.Interface, error)
	ListByCategory(ctx context.Context, catID int64, projection bson.M) ([]domain.Interface, error)
	ListByOptionWithPage(ctx context.Context, filter bson.M, page, limit int64) ([]domain.Interface, error)
	CountByProject(ctx context.Context, projectID int64) (int64, error)
	Count(ctx context.Context, filter bson.M) (int64, error)
	SoftDelete(ctx context.Context, id int64) error
	SoftDeleteByCategory(ctx context.Context, catID int64) error
	Update(ctx context.Context, id int64, updateFields bson.M) error
	UpdateIndex(ctx context.Context, id, index int64) error
}

type CategoryRepository interface {
	Create(ctx context.Context, cat *domain.InterfaceCategory) error
	Get(ctx context.Context, id int64) (*domain.InterfaceCategory, error)
	ListByProject(ctx context.Context, projectID int64) ([]domain.InterfaceCategory, error)
	Update(ctx context.Context, id int64, updates bson.M) error
	UpdateIndex(ctx context.Context, id, index int64) error
	SoftDelete(ctx context.Context, id int64) error
}

type Service struct {
	Interfaces InterfaceRepository
	Categories CategoryRepository
}

func (s *Service) Add(ctx context.Context, input AddInput) (*domain.Interface, int64, string, error) {
	if strings.TrimSpace(input.Title) == "" || strings.TrimSpace(input.Path) == "" || input.ProjectID <= 0 {
		return nil, 400, "接口名称、路径或项目不能为空", nil
	}
	method := strings.ToUpper(strings.TrimSpace(input.Method))
	if method == "" {
		method = "GET"
	}
	path, queryPath, reqParams, typ, code, msg := normalizePathAndParams(input.Path, input.ReqParams)
	if code != 0 {
		return nil, code, msg, nil
	}
	existing, err := s.Interfaces.FindByPath(ctx, input.ProjectID, path, method, bson.M{"_id": 1})
	if err != nil {
		return nil, 0, "", err
	}
	if len(existing) > 0 {
		return nil, 40022, "已存在的接口:" + path + "[" + method + "]", nil
	}
	status := input.Status
	if status == "" {
		status = "undone"
	}
	reqBodyType := strings.ToLower(strings.TrimSpace(input.ReqBodyType))
	if reqBodyType == "" {
		reqBodyType = "json"
	}
	resBodyType := strings.ToLower(strings.TrimSpace(input.ResBodyType))
	if resBodyType == "" {
		resBodyType = "json"
	}
	reqHeaders := normalizeContentType(reqBodyType, input.ReqHeaders, input.ReqBodyForm)
	now := time.Now().Unix()
	iface := &domain.Interface{
		Title:               strings.TrimSpace(input.Title),
		Path:                path,
		Method:              method,
		ProjectID:           input.ProjectID,
		CatID:               input.CatID,
		Desc:                input.Desc,
		Markdown:            input.Markdown,
		AddTime:             now,
		UpTime:              now,
		Status:              status,
		Type:                typ,
		QueryPath:           queryPath,
		ReqQuery:            input.ReqQuery,
		ReqHeaders:          reqHeaders,
		ReqParams:           reqParams,
		ReqBodyType:         reqBodyType,
		ReqBodyIsJSONSchema: input.ReqBodyIsJSONSchema,
		ReqBodyForm:         input.ReqBodyForm,
		ReqBodyOther:        input.ReqBodyOther,
		ResBodyType:         resBodyType,
		ResBody:             input.ResBody,
		ResBodyIsJSONSchema: input.ResBodyIsJSONSchema,
		CustomFieldValue:    input.CustomFieldValue,
		APIOpened:           input.APIOpened,
		Tag:                 input.Tag,
	}
	if err := s.Interfaces.Create(ctx, iface); err != nil {
		return nil, 0, "", err
	}
	return iface, 0, "成功！", nil
}

func (s *Service) Get(ctx context.Context, id int64) (*domain.Interface, int64, string, error) {
	if id <= 0 {
		return nil, 400, "接口不存在", nil
	}
	iface, err := s.Interfaces.Get(ctx, id)
	if err != nil {
		return nil, 0, "", err
	}
	if iface == nil {
		return nil, 404, "接口不存在", nil
	}
	return iface, 0, "成功！", nil
}

func (s *Service) List(ctx context.Context, projectID, page, limit int64, statuses, tags []string) ([]domain.Interface, int64, error) {
	filter := interfaceFilter(bson.M{"project_id": projectID}, statuses, tags)
	list, err := s.Interfaces.ListByOptionWithPage(ctx, filter, page, limit)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.Interfaces.Count(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *Service) ListByCategory(ctx context.Context, catID, page, limit int64, statuses, tags []string) ([]domain.Interface, int64, error) {
	filter := interfaceFilter(bson.M{"catid": catID}, statuses, tags)
	list, err := s.Interfaces.ListByOptionWithPage(ctx, filter, page, limit)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.Interfaces.Count(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *Service) Update(ctx context.Context, input UpdateInput) (int64, string, error) {
	if input.ID <= 0 {
		return 400, "接口不存在", nil
	}
	current, err := s.Interfaces.Get(ctx, input.ID)
	if err != nil {
		return 0, "", err
	}
	if current == nil {
		return 400, "不存在的接口", nil
	}
	updates := input.Fields
	if updates == nil {
		updates = bson.M{}
		if strings.TrimSpace(input.Title) != "" {
			updates["title"] = strings.TrimSpace(input.Title)
		}
		if strings.TrimSpace(input.Path) != "" {
			updates["path"] = strings.TrimSpace(input.Path)
		}
		if input.Method != "" {
			updates["method"] = strings.ToUpper(strings.TrimSpace(input.Method))
		}
		if input.CatID > 0 {
			updates["catid"] = input.CatID
		}
		if input.Desc != "" {
			updates["desc"] = input.Desc
		}
		if input.ReqBodyOther != "" {
			updates["req_body_other"] = input.ReqBodyOther
		}
		if input.ResBody != "" {
			updates["res_body"] = input.ResBody
		}
	}
	if rawPath, ok := updates["path"].(string); ok {
		path, queryPath, params, typ, code, msg := normalizePathAndParams(rawPath, current.ReqParams)
		if v, ok := updates["req_params"].([]domain.InterfaceSimpleParam); ok {
			path, queryPath, params, typ, code, msg = normalizePathAndParams(rawPath, v)
		}
		if code != 0 {
			return code, msg, nil
		}
		updates["path"] = path
		updates["query_path"] = queryPath
		updates["req_params"] = params
		updates["type"] = typ
	}
	if _, ok := updates["req_params"]; ok {
		params, _ := updates["req_params"].([]domain.InterfaceSimpleParam)
		if len(params) > 0 {
			updates["type"] = "var"
		} else {
			updates["type"] = "static"
			updates["req_params"] = []domain.InterfaceSimpleParam{}
		}
	}
	if method, ok := updates["method"].(string); ok {
		updates["method"] = strings.ToUpper(strings.TrimSpace(method))
	}
	if reqBodyType, ok := updates["req_body_type"].(string); ok {
		updates["req_body_type"] = strings.ToLower(strings.TrimSpace(reqBodyType))
	}
	if resBodyType, ok := updates["res_body_type"].(string); ok {
		updates["res_body_type"] = strings.ToLower(strings.TrimSpace(resBodyType))
	}
	if _, ok := updates["req_body_type"]; ok || updates["req_headers"] != nil || updates["req_body_form"] != nil {
		reqBodyType := current.ReqBodyType
		if v, ok := updates["req_body_type"].(string); ok {
			reqBodyType = v
		}
		reqHeaders := current.ReqHeaders
		if v, ok := updates["req_headers"].([]domain.InterfaceKeyValue); ok {
			reqHeaders = v
		}
		reqBodyForm := current.ReqBodyForm
		if v, ok := updates["req_body_form"].([]domain.InterfaceKeyValue); ok {
			reqBodyForm = v
		}
		updates["req_headers"] = normalizeContentType(reqBodyType, reqHeaders, reqBodyForm)
	}
	newPath := current.Path
	if v, ok := updates["path"].(string); ok {
		newPath = v
	}
	newMethod := current.Method
	if v, ok := updates["method"].(string); ok {
		newMethod = v
	}
	if newPath != current.Path || newMethod != current.Method {
		existing, err := s.Interfaces.FindByPath(ctx, current.ProjectID, newPath, newMethod, bson.M{"_id": 1})
		if err != nil {
			return 0, "", err
		}
		for _, item := range existing {
			if item.ID != current.ID {
				return 401, "已存在的接口:" + newPath + "[" + newMethod + "]", nil
			}
		}
	}
	if err := s.Interfaces.Update(ctx, input.ID, updates); err != nil {
		return 0, "", err
	}
	return 0, "成功！", nil
}

func (s *Service) Delete(ctx context.Context, id int64) (int64, string, error) {
	if id <= 0 {
		return 400, "接口不存在", nil
	}
	if err := s.Interfaces.SoftDelete(ctx, id); err != nil {
		return 0, "", err
	}
	return 0, "成功！", nil
}

func (s *Service) AddCategory(ctx context.Context, projectID int64, name, desc string) (*domain.InterfaceCategory, int64, string, error) {
	name = strings.TrimSpace(name)
	if projectID <= 0 || name == "" {
		return nil, 400, "分类名称或项目不能为空", nil
	}
	now := time.Now().Unix()
	cat := &domain.InterfaceCategory{Name: name, ProjectID: projectID, Desc: desc, AddTime: now, UpTime: now}
	if err := s.Categories.Create(ctx, cat); err != nil {
		return nil, 0, "", err
	}
	return cat, 0, "成功！", nil
}

func (s *Service) ListMenu(ctx context.Context, projectID int64) ([]MenuCategory, error) {
	cats, err := s.Categories.ListByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	menu := make([]MenuCategory, 0, len(cats))
	for _, cat := range cats {
		items, err := s.Interfaces.ListByCategory(ctx, cat.ID, nil)
		if err != nil {
			return nil, err
		}
		menu = append(menu, MenuCategory{Category: cat, Interfaces: items})
	}
	return menu, nil
}

func (s *Service) UpdateIndex(ctx context.Context, id, index int64) error {
	return s.Interfaces.UpdateIndex(ctx, id, index)
}

func (s *Service) UpdateCategoryIndex(ctx context.Context, id, index int64) error {
	return s.Categories.UpdateIndex(ctx, id, index)
}

func (s *Service) UpdateCategory(ctx context.Context, id int64, name, desc string) (int64, string, error) {
	if id <= 0 {
		return 400, "分类不存在", nil
	}
	updates := bson.M{}
	if strings.TrimSpace(name) != "" {
		updates["name"] = strings.TrimSpace(name)
	}
	if desc != "" {
		updates["desc"] = desc
	}
	if err := s.Categories.Update(ctx, id, updates); err != nil {
		return 0, "", err
	}
	return 0, "成功！", nil
}

func (s *Service) DeleteCategory(ctx context.Context, id int64) (int64, string, error) {
	if id <= 0 {
		return 400, "分类不存在", nil
	}
	if err := s.Interfaces.SoftDeleteByCategory(ctx, id); err != nil {
		return 0, "", err
	}
	if err := s.Categories.SoftDelete(ctx, id); err != nil {
		return 0, "", err
	}
	return 0, "成功！", nil
}

type AddInput struct {
	ProjectID           int64
	Title               string
	Path                string
	Method              string
	CatID               int64
	Desc                string
	Markdown            string
	Status              string
	ReqQuery            []domain.InterfaceKeyValue
	ReqHeaders          []domain.InterfaceKeyValue
	ReqParams           []domain.InterfaceSimpleParam
	ReqBodyType         string
	ReqBodyForm         []domain.InterfaceKeyValue
	ReqBodyOther        string
	ReqBodyIsJSONSchema bool
	ResBodyType         string
	ResBody             string
	ResBodyIsJSONSchema bool
	CustomFieldValue    string
	APIOpened           bool
	Tag                 []string
}

type UpdateInput struct {
	ID           int64
	Title        string
	Path         string
	Method       string
	CatID        int64
	Desc         string
	ReqBodyOther string
	ResBody      string
	Fields       bson.M
}

type MenuCategory struct {
	Category   domain.InterfaceCategory
	Interfaces []domain.Interface
}

func interfaceFilter(base bson.M, statuses, tags []string) bson.M {
	if len(statuses) == 1 {
		base["status"] = statuses[0]
	} else if len(statuses) > 1 {
		base["status"] = bson.M{"$in": statuses}
	}
	if len(tags) == 1 {
		base["tag"] = tags[0]
	} else if len(tags) > 1 {
		base["tag"] = bson.M{"$in": tags}
	}
	return base
}

func normalizePathAndParams(rawPath string, reqParams []domain.InterfaceSimpleParam) (string, domain.InterfaceQueryPath, []domain.InterfaceSimpleParam, string, int64, string) {
	path := strings.TrimSpace(rawPath)
	parsed, err := url.Parse(path)
	if err != nil {
		return "", domain.InterfaceQueryPath{}, nil, "", 400, "path第一位必需为 /, 只允许由 字母数字-/_:.! 组成"
	}
	pathname := parsed.Path
	if !yapiPathPattern.MatchString(pathname) {
		return "", domain.InterfaceQueryPath{}, nil, "", 400, "path第一位必需为 /, 只允许由 字母数字-/_:.! 组成"
	}
	queryParams := make([]domain.InterfaceQueryParam, 0, len(parsed.Query()))
	for name, values := range parsed.Query() {
		value := ""
		if len(values) > 0 {
			value = values[0]
		}
		queryParams = append(queryParams, domain.InterfaceQueryParam{Name: name, Value: value})
	}
	reqParams = handleVarPath(path, reqParams)
	typ := "static"
	if len(reqParams) > 0 {
		typ = "var"
	}
	return path, domain.InterfaceQueryPath{Path: pathname, Params: queryParams}, reqParams, typ, 0, ""
}

func handleVarPath(path string, params []domain.InterfaceSimpleParam) []domain.InterfaceSimpleParam {
	out := make([]domain.InterfaceSimpleParam, 0, len(params))
	seen := map[string]bool{}
	for _, item := range params {
		if strings.TrimSpace(item.Name) == "" {
			continue
		}
		out = append(out, item)
		seen[item.Name] = true
	}
	insert := func(name string) {
		if name == "" || seen[name] {
			return
		}
		out = append(out, domain.InterfaceSimpleParam{Name: name, Desc: ""})
		seen[name] = true
	}
	for _, part := range strings.Split(path, "/") {
		if strings.HasPrefix(part, ":") {
			insert(strings.TrimPrefix(part, ":"))
		}
	}
	for rest := path; ; {
		start := strings.Index(rest, "{")
		if start < 0 {
			break
		}
		rest = rest[start+1:]
		end := strings.Index(rest, "}")
		if end < 0 {
			break
		}
		insert(rest[:end])
		rest = rest[end+1:]
	}
	return out
}

func normalizeContentType(reqBodyType string, headers []domain.InterfaceKeyValue, bodyForm []domain.InterfaceKeyValue) []domain.InterfaceKeyValue {
	reqBodyType = strings.ToLower(strings.TrimSpace(reqBodyType))
	if reqBodyType != "form" && reqBodyType != "json" {
		return headers
	}
	value := "application/json"
	if reqBodyType == "form" {
		value = "application/x-www-form-urlencoded"
		for _, item := range bodyForm {
			if item.Type == "file" {
				value = "multipart/form-data"
				break
			}
		}
	}
	for i := range headers {
		if headers[i].Name == "Content-Type" {
			headers[i].Value = value
			return headers
		}
	}
	return append([]domain.InterfaceKeyValue{{Name: "Content-Type", Value: value}}, headers...)
}
