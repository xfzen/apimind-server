package apimind

import (
	"context"
	"encoding/json"
	"html"
	"strings"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/domain"

	"github.com/zeromicro/go-zero/core/logx"
)

type ExportFullPluginDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// ExportFullPluginData returns the JSON shape produced by yapi-plugin-gen-services.
func NewExportFullPluginDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ExportFullPluginDataLogic {
	return &ExportFullPluginDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ExportFullPluginDataLogic) ExportFullPluginData(req *types.OpenPluginExportFullReq) (any, int64, string, error) {
	if req.Pid <= 0 {
		return nil, 200, "pid 不为空", nil
	}
	if req.Type != "" && req.Type != "json" {
		return nil, 400, "仅支持 json 导出", nil
	}
	projectID, invalid, err := openProjectID(l.ctx, l.svcCtx, req.Token)
	if err != nil {
		return nil, 0, "", err
	}
	if invalid != nil {
		return nil, invalid.Errcode, invalid.Errmsg, nil
	}
	if projectID != req.Pid {
		return nil, 40022, "token 验证失败", nil
	}
	project, err := l.svcCtx.Projects.Get(l.ctx, req.Pid)
	if err != nil {
		return nil, 0, "", err
	}
	if project == nil {
		return nil, 404, "项目不存在", nil
	}
	cats, err := l.svcCtx.Categories.ListByProject(l.ctx, req.Pid)
	if err != nil {
		return nil, 0, "", err
	}
	out := make([]map[string]any, 0, len(cats))
	for _, cat := range cats {
		interfaces, err := l.svcCtx.Interfaces.ListByStatus(l.ctx, cat.ID, req.Status)
		if err != nil {
			return nil, 0, "", err
		}
		if len(interfaces) == 0 {
			continue
		}
		out = append(out, exportFullCategory(*project, cat, interfaces))
	}
	return out, 0, "成功！", nil
}

type pluginExportResult struct {
	Body       []byte
	ContentTyp string
	Filename   string
}

func ExportPluginData(ctx context.Context, svcCtx *svc.ServiceContext, req *types.PluginExportReq) (*pluginExportResult, int64, string, error) {
	project, data, code, msg, err := exportDataSet(ctx, svcCtx, req)
	if err != nil {
		return nil, 0, "", err
	}
	if code != 0 {
		return nil, code, msg, nil
	}

	switch req.Type {
	case "markdown":
		return &pluginExportResult{
			Body:       []byte(exportMarkdown(*project, data)),
			ContentTyp: "application/octet-stream",
			Filename:   "api.md",
		}, 0, "成功！", nil
	case "json":
		body, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			return nil, 0, "", err
		}
		return &pluginExportResult{Body: body, ContentTyp: "application/octet-stream", Filename: "api.json"}, 0, "成功！", nil
	default:
		md := exportMarkdown(*project, data)
		body := "<!DOCTYPE html><html><head><meta charset=\"utf-8\"><title>" + html.EscapeString(project.Name) + "</title></head><body><pre>" + html.EscapeString(md) + "</pre></body></html>"
		return &pluginExportResult{
			Body:       []byte(body),
			ContentTyp: "application/octet-stream",
			Filename:   "api.html",
		}, 0, "成功！", nil
	}
}

func ExportSwaggerPluginData(ctx context.Context, svcCtx *svc.ServiceContext, req *types.PluginExportReq) (*pluginExportResult, int64, string, error) {
	if req.Type != "" && req.Type != "OpenAPIV2" {
		return nil, 400, "type 无效参数", nil
	}
	project, data, code, msg, err := exportDataSet(ctx, svcCtx, req)
	if err != nil {
		return nil, 0, "", err
	}
	if code != 0 {
		return nil, code, msg, nil
	}
	body, err := json.MarshalIndent(exportSwaggerV2(*project, data), "", "  ")
	if err != nil {
		return nil, 0, "", err
	}
	return &pluginExportResult{Body: body, ContentTyp: "application/octet-stream", Filename: "swaggerApi.json"}, 0, "成功！", nil
}

func exportDataSet(ctx context.Context, svcCtx *svc.ServiceContext, req *types.PluginExportReq) (*domain.Project, []map[string]any, int64, string, error) {
	if req.Pid <= 0 {
		return nil, nil, 200, "pid 不为空", nil
	}
	if req.Token != "" {
		projectID, invalid, err := openProjectID(ctx, svcCtx, req.Token)
		if err != nil {
			return nil, nil, 0, "", err
		}
		if invalid != nil {
			return nil, nil, invalid.Errcode, invalid.Errmsg, nil
		}
		req.Pid = projectID
	}
	project, err := svcCtx.Projects.Get(ctx, req.Pid)
	if err != nil {
		return nil, nil, 0, "", err
	}
	if project == nil {
		return nil, nil, 404, "项目不存在", nil
	}
	cats, err := svcCtx.Categories.ListByProject(ctx, req.Pid)
	if err != nil {
		return nil, nil, 0, "", err
	}
	data := make([]map[string]any, 0, len(cats))
	for _, cat := range cats {
		interfaces, err := svcCtx.Interfaces.ListByStatus(ctx, cat.ID, req.Status)
		if err != nil {
			return nil, nil, 0, "", err
		}
		if len(interfaces) == 0 {
			continue
		}
		data = append(data, exportCategory(*project, cat, interfaces, false))
	}
	return project, data, 0, "成功！", nil
}

func exportSwaggerV2(project domain.Project, cats []map[string]any) map[string]any {
	tags := make([]map[string]any, 0, len(cats))
	paths := map[string]any{}
	for _, cat := range cats {
		catName := toString(cat["name"])
		tags = append(tags, map[string]any{
			"name":        catName,
			"description": toString(cat["desc"]),
		})
		list, _ := cat["list"].([]map[string]any)
		for _, api := range list {
			path := toString(api["path"])
			method := strings.ToLower(toString(api["method"]))
			if path == "" || method == "" {
				continue
			}
			pathItem, _ := paths[path].(map[string]any)
			if pathItem == nil {
				pathItem = map[string]any{}
				paths[path] = pathItem
			}
			pathItem[method] = map[string]any{
				"tags":        []string{catName},
				"summary":     toString(api["title"]),
				"description": toString(api["markdown"]),
				"parameters":  exportSwaggerParameters(api),
				"responses": map[string]any{
					"200": map[string]any{"description": "successful operation"},
				},
			}
		}
	}
	basePath := project.BasePath
	if basePath == "" {
		basePath = "/"
	}
	return map[string]any{
		"swagger": "2.0",
		"info": map[string]any{
			"title":       project.Name,
			"version":     "last",
			"description": project.Desc,
		},
		"basePath": basePath,
		"tags":     tags,
		"schemes":  []string{"http"},
		"paths":    paths,
	}
}

func exportSwaggerParameters(api map[string]any) []map[string]any {
	params := make([]map[string]any, 0)
	for _, item := range asInterfaceKeyValues(api["req_headers"]) {
		if item.Name == "Content-Type" {
			continue
		}
		params = append(params, map[string]any{
			"name":        item.Name,
			"in":          "header",
			"description": item.Name + " (Only:" + item.Value + ")",
			"required":    item.Required == "1",
			"type":        "string",
			"default":     item.Value,
		})
	}
	for _, item := range asInterfaceSimpleParams(api["req_params"]) {
		params = append(params, map[string]any{
			"name":        item.Name,
			"in":          "path",
			"description": item.Desc,
			"required":    true,
			"type":        "string",
		})
	}
	for _, item := range asInterfaceKeyValues(api["req_query"]) {
		params = append(params, map[string]any{
			"name":        item.Name,
			"in":          "query",
			"description": item.Desc,
			"required":    item.Required == "1",
			"type":        "string",
		})
	}
	return params
}

func asInterfaceKeyValues(value any) []domain.InterfaceKeyValue {
	if values, ok := value.([]domain.InterfaceKeyValue); ok {
		return values
	}
	return nil
}

func asInterfaceSimpleParams(value any) []domain.InterfaceSimpleParam {
	if values, ok := value.([]domain.InterfaceSimpleParam); ok {
		return values
	}
	return nil
}

func exportMarkdown(project domain.Project, cats []map[string]any) string {
	var b strings.Builder
	b.WriteString("# ")
	b.WriteString(project.Name)
	b.WriteString("\n\n")
	if project.Desc != "" {
		b.WriteString(project.Desc)
		b.WriteString("\n\n")
	}
	for _, cat := range cats {
		b.WriteString("## ")
		b.WriteString(toString(cat["name"]))
		b.WriteString("\n\n")
		list, _ := cat["list"].([]map[string]any)
		for _, api := range list {
			b.WriteString("### ")
			b.WriteString(toString(api["title"]))
			b.WriteString("\n\n")
			b.WriteString("- Method: ")
			b.WriteString(toString(api["method"]))
			b.WriteString("\n")
			b.WriteString("- Path: ")
			b.WriteString(toString(api["path"]))
			b.WriteString("\n\n")
			if desc := toString(api["desc"]); desc != "" {
				b.WriteString(desc)
				b.WriteString("\n\n")
			}
		}
	}
	return b.String()
}

func toString(value any) string {
	if value == nil {
		return ""
	}
	if s, ok := value.(string); ok {
		return s
	}
	return ""
}

func exportFullCategory(project domain.Project, cat domain.InterfaceCategory, interfaces []domain.Interface) map[string]any {
	return exportCategory(project, cat, interfaces, true)
}

func exportCategory(project domain.Project, cat domain.InterfaceCategory, interfaces []domain.Interface, fullPath bool) map[string]any {
	list := make([]map[string]any, 0, len(interfaces))
	for _, iface := range interfaces {
		list = append(list, exportInterface(project.BasePath, iface, fullPath))
	}
	out := map[string]any{
		"name":     cat.Name,
		"desc":     cat.Desc,
		"add_time": cat.AddTime,
		"up_time":  cat.UpTime,
		"index":    cat.Index,
		"list":     list,
	}
	if fullPath {
		out["proBasepath"] = project.BasePath
		out["proName"] = project.Name
		out["proDescription"] = project.Desc
	}
	return out
}

func exportFullInterface(basePath string, iface domain.Interface) map[string]any {
	return exportInterface(basePath, iface, true)
}

func exportInterface(basePath string, iface domain.Interface, fullPath bool) map[string]any {
	path := iface.Path
	queryPath := iface.QueryPath
	queryPathSource := queryPath.Path
	if queryPathSource == "" {
		queryPathSource = iface.Path
	}
	queryPath.Path = queryPathSource
	if fullPath {
		path = joinYapiPath(basePath, iface.Path)
		queryPath.Path = joinYapiPath(basePath, queryPathSource)
	}
	return map[string]any{
		"title":                   iface.Title,
		"path":                    path,
		"method":                  iface.Method,
		"status":                  iface.Status,
		"desc":                    iface.Desc,
		"markdown":                iface.Markdown,
		"add_time":                iface.AddTime,
		"up_time":                 iface.UpTime,
		"type":                    iface.Type,
		"query_path":              queryPath,
		"req_query":               emptyInterfaceKeyValues(iface.ReqQuery),
		"req_headers":             emptyInterfaceKeyValues(iface.ReqHeaders),
		"req_params":              emptyInterfaceSimpleParams(iface.ReqParams),
		"req_body_type":           iface.ReqBodyType,
		"req_body_is_json_schema": iface.ReqBodyIsJSONSchema,
		"req_body_form":           emptyInterfaceKeyValues(iface.ReqBodyForm),
		"req_body_other":          iface.ReqBodyOther,
		"res_body_type":           iface.ResBodyType,
		"res_body":                iface.ResBody,
		"res_body_is_json_schema": iface.ResBodyIsJSONSchema,
		"custom_field_value":      iface.CustomFieldValue,
		"field2":                  iface.Field2,
		"field3":                  iface.Field3,
		"api_opened":              iface.APIOpened,
		"index":                   iface.Index,
		"tag":                     emptyStrings(iface.Tag),
	}
}

func joinYapiPath(basePath, path string) string {
	if path == "" {
		trimmedBase := strings.Trim(basePath, "/")
		if trimmedBase == "" {
			return ""
		}
		return "/" + trimmedBase
	}
	if basePath == "" {
		return "/" + strings.TrimLeft(path, "/")
	}
	joined := strings.TrimRight(basePath, "/") + "/" + strings.TrimLeft(path, "/")
	return "/" + strings.Trim(joined, "/")
}

func emptyInterfaceKeyValues(values []domain.InterfaceKeyValue) []domain.InterfaceKeyValue {
	if values == nil {
		return []domain.InterfaceKeyValue{}
	}
	return values
}

func emptyInterfaceSimpleParams(values []domain.InterfaceSimpleParam) []domain.InterfaceSimpleParam {
	if values == nil {
		return []domain.InterfaceSimpleParam{}
	}
	return values
}

func emptyStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}
