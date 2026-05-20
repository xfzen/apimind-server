package export

import (
	"context"
	"encoding/json"
	"html"
	"strings"

	"apimind/internal/domain"
)

type ProjectRepository interface {
	Get(ctx context.Context, id int64) (*domain.Project, error)
}

type CategoryRepository interface {
	ListByProject(ctx context.Context, projectID int64) ([]domain.InterfaceCategory, error)
}

type InterfaceRepository interface {
	ListByStatus(ctx context.Context, catID int64, status string) ([]domain.Interface, error)
}

type WikiRepository interface {
	Get(ctx context.Context, projectID int64) (*domain.Wiki, error)
}

type File struct {
	Body        []byte
	ContentType string
	Filename    string
}

type Service struct {
	Projects   ProjectRepository
	Categories CategoryRepository
	Interfaces InterfaceRepository
	Wikis      WikiRepository
}

func NewService(projects ProjectRepository, categories CategoryRepository, interfaces InterfaceRepository, wikis ...WikiRepository) *Service {
	var wikiRepo WikiRepository
	if len(wikis) > 0 {
		wikiRepo = wikis[0]
	}
	return &Service{
		Projects:   projects,
		Categories: categories,
		Interfaces: interfaces,
		Wikis:      wikiRepo,
	}
}

func (s *Service) DataExport(ctx context.Context, projectID int64, typ string, status string, includeWiki ...bool) (*File, int64, string, error) {
	project, data, code, msg, err := s.dataSet(ctx, projectID, status, false)
	if err != nil || code != 0 {
		return nil, code, msg, err
	}
	var wiki *domain.Wiki
	if len(includeWiki) > 0 && includeWiki[0] && s.Wikis != nil {
		wiki, err = s.Wikis.Get(ctx, projectID)
		if err != nil {
			return nil, 0, "", err
		}
	}

	switch typ {
	case "markdown":
		return &File{
			Body:        []byte(exportMarkdown(*project, data, wiki)),
			ContentType: "application/octet-stream",
			Filename:    "api.md",
		}, 0, "成功！", nil
	case "json":
		body, err := json.MarshalIndent(data, "", "  ")
		if err != nil {
			return nil, 0, "", err
		}
		return &File{Body: body, ContentType: "application/octet-stream", Filename: "api.json"}, 0, "成功！", nil
	default:
		return &File{
			Body:        []byte(exportHTML(*project, data, wiki)),
			ContentType: "application/octet-stream",
			Filename:    "api.html",
		}, 0, "成功！", nil
	}
}

func (s *Service) SwaggerV2(ctx context.Context, projectID int64, status string) (*File, int64, string, error) {
	project, data, code, msg, err := s.dataSet(ctx, projectID, status, false)
	if err != nil || code != 0 {
		return nil, code, msg, err
	}
	body, err := json.MarshalIndent(exportSwaggerV2(*project, data), "", "  ")
	if err != nil {
		return nil, 0, "", err
	}
	return &File{Body: body, ContentType: "application/octet-stream", Filename: "swaggerApi.json"}, 0, "成功！", nil
}

func (s *Service) FullPathJSON(ctx context.Context, projectID int64, status string) (any, int64, string, error) {
	_, data, code, msg, err := s.dataSet(ctx, projectID, status, true)
	if err != nil || code != 0 {
		return nil, code, msg, err
	}
	return data, 0, "成功！", nil
}

func (s *Service) dataSet(ctx context.Context, projectID int64, status string, fullPath bool) (*domain.Project, []map[string]any, int64, string, error) {
	if projectID <= 0 {
		return nil, nil, 200, "pid 不为空", nil
	}
	project, err := s.Projects.Get(ctx, projectID)
	if err != nil {
		return nil, nil, 0, "", err
	}
	if project == nil {
		return nil, nil, 404, "项目不存在", nil
	}
	cats, err := s.Categories.ListByProject(ctx, projectID)
	if err != nil {
		return nil, nil, 0, "", err
	}
	data := make([]map[string]any, 0, len(cats))
	for _, cat := range cats {
		interfaces, err := s.Interfaces.ListByStatus(ctx, cat.ID, status)
		if err != nil {
			return nil, nil, 0, "", err
		}
		if len(interfaces) == 0 {
			continue
		}
		data = append(data, exportCategory(*project, cat, interfaces, fullPath))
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
					"200": map[string]any{
						"description": "successful operation",
						"schema":      exportSwaggerResponseSchema(api),
					},
				},
			}
			if consumes := exportSwaggerConsumes(api); len(consumes) > 0 {
				pathItem[method].(map[string]any)["consumes"] = consumes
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
	switch toString(api["req_body_type"]) {
	case "form":
		for _, item := range asInterfaceKeyValues(api["req_body_form"]) {
			typ := "file"
			if item.Type == "text" || item.Type == "" {
				typ = "string"
			}
			params = append(params, map[string]any{
				"name":        item.Name,
				"in":          "formData",
				"required":    item.Required == "1",
				"description": item.Desc,
				"type":        typ,
			})
		}
	case "json":
		if body := parseJSONObject(toString(api["req_body_other"])); body != nil {
			params = append(params, map[string]any{
				"name":        "root",
				"in":          "body",
				"description": toString(body["description"]),
				"schema":      body,
			})
		}
	case "file":
		params = append(params, map[string]any{
			"name":        "upfile",
			"in":          "formData",
			"description": toString(api["req_body_other"]),
			"type":        "file",
		})
	case "raw":
		params = append(params, map[string]any{
			"name":        "raw",
			"in":          "body",
			"description": "raw paramter",
			"schema": map[string]any{
				"type":    "string",
				"format":  "binary",
				"default": toString(api["req_body_other"]),
			},
		})
	}
	return params
}

func exportSwaggerConsumes(api map[string]any) []string {
	switch toString(api["req_body_type"]) {
	case "form", "file":
		return []string{"multipart/form-data"}
	case "json":
		return []string{"application/json"}
	case "raw":
		return []string{"text/plain"}
	default:
		return nil
	}
}

func exportSwaggerResponseSchema(api map[string]any) map[string]any {
	switch toString(api["res_body_type"]) {
	case "raw":
		return map[string]any{
			"type":    "string",
			"format":  "binary",
			"default": toString(api["res_body"]),
		}
	case "json":
		if body := parseJSONObject(toString(api["res_body"])); body != nil {
			return body
		}
	}
	return map[string]any{}
}

func parseJSONObject(raw string) map[string]any {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	return out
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

func exportMarkdown(project domain.Project, cats []map[string]any, wiki *domain.Wiki) string {
	var b strings.Builder
	b.WriteString(`<h1 class="curproject-name"> `)
	b.WriteString(project.Name)
	b.WriteString(" </h1>\n")
	if project.Desc != "" {
		b.WriteString(project.Desc)
		b.WriteString("\n\n")
	}
	if wiki != nil && wiki.Desc != "" {
		b.WriteString("\n### 公共信息\n")
		b.WriteString(wiki.Desc)
		b.WriteString("\n\n")
	}
	for _, cat := range cats {
		b.WriteString("# ")
		b.WriteString(toString(cat["name"]))
		b.WriteString("\n\n")
		list, _ := cat["list"].([]map[string]any)
		for _, api := range list {
			b.WriteString("## ")
			b.WriteString(toString(api["title"]))
			b.WriteString("\n\n")

			b.WriteString("### 基本信息\n\n")
			b.WriteString("**Path：** ")
			b.WriteString(joinYapiPath(project.BasePath, toString(api["path"])))
			b.WriteString("\n\n")
			b.WriteString("**Method：** ")
			b.WriteString(toString(api["method"]))
			b.WriteString("\n\n")
			b.WriteString("**接口描述：**\n")
			b.WriteString(toString(api["desc"]))
			b.WriteString("\n\n")

			b.WriteString("### 请求参数\n")
			writeMarkdownHeaders(&b, asInterfaceKeyValues(api["req_headers"]))
			writeMarkdownPathParams(&b, asInterfaceSimpleParams(api["req_params"]))
			writeMarkdownQuery(&b, asInterfaceKeyValues(api["req_query"]))
			writeMarkdownBody(&b, api)
			writeMarkdownResponse(&b, api)
		}
	}
	return b.String()
}

func writeMarkdownHeaders(b *strings.Builder, headers []domain.InterfaceKeyValue) {
	if len(headers) == 0 {
		return
	}
	b.WriteString("**Headers**\n\n")
	b.WriteString("| 参数名称  | 参数值  |  是否必须 | 示例  | 备注  |\n")
	b.WriteString("| ------------ | ------------ | ------------ | ------------ | ------------ |\n")
	for _, item := range headers {
		b.WriteString("| ")
		b.WriteString(item.Name)
		b.WriteString("  |  ")
		b.WriteString(item.Value)
		b.WriteString(" | ")
		b.WriteString(requiredText(item.Required))
		b.WriteString("  |  ")
		b.WriteString(markdownCell(item.Example))
		b.WriteString(" |  ")
		b.WriteString(markdownCell(item.Desc))
		b.WriteString(" |\n")
	}
	b.WriteString("\n")
}

func writeMarkdownPathParams(b *strings.Builder, params []domain.InterfaceSimpleParam) {
	if len(params) == 0 {
		return
	}
	b.WriteString("**路径参数**\n\n")
	b.WriteString("| 参数名称 | 示例  | 备注  |\n")
	b.WriteString("| ------------ | ------------ | ------------ |\n")
	for _, item := range params {
		b.WriteString("| ")
		b.WriteString(item.Name)
		b.WriteString(" |  ")
		b.WriteString(markdownCell(item.Example))
		b.WriteString(" |  ")
		b.WriteString(markdownCell(item.Desc))
		b.WriteString(" |\n")
	}
	b.WriteString("\n")
}

func writeMarkdownQuery(b *strings.Builder, query []domain.InterfaceKeyValue) {
	if len(query) == 0 {
		return
	}
	b.WriteString("**Query**\n\n")
	b.WriteString("| 参数名称  |  是否必须 | 示例  | 备注  |\n")
	b.WriteString("| ------------ | ------------ | ------------ | ------------ |\n")
	for _, item := range query {
		b.WriteString("| ")
		b.WriteString(item.Name)
		b.WriteString(" | ")
		b.WriteString(requiredText(item.Required))
		b.WriteString("  |  ")
		b.WriteString(markdownCell(item.Example))
		b.WriteString(" |  ")
		b.WriteString(markdownCell(item.Desc))
		b.WriteString(" |\n")
	}
	b.WriteString("\n")
}

func writeMarkdownBody(b *strings.Builder, api map[string]any) {
	bodyType := toString(api["req_body_type"])
	form := asInterfaceKeyValues(api["req_body_form"])
	bodyOther := toString(api["req_body_other"])
	if bodyType == "form" && len(form) > 0 {
		b.WriteString("**Body**\n\n")
		b.WriteString("| 参数名称  | 参数类型  |  是否必须 | 示例  | 备注  |\n")
		b.WriteString("| ------------ | ------------ | ------------ | ------------ | ------------ |\n")
		for _, item := range form {
			b.WriteString("| ")
			b.WriteString(item.Name)
			b.WriteString(" | ")
			b.WriteString(item.Type)
			b.WriteString("  |  ")
			b.WriteString(requiredText(item.Required))
			b.WriteString(" |  ")
			b.WriteString(markdownCell(item.Example))
			b.WriteString("  |  ")
			b.WriteString(markdownCell(item.Desc))
			b.WriteString(" |\n")
		}
		b.WriteString("\n")
		return
	}
	if bodyOther == "" {
		return
	}
	b.WriteString("**Body**\n\n")
	if toBool(api["req_body_is_json_schema"]) {
		writeMarkdownSchemaTable(b, bodyOther)
		return
	}
	b.WriteString("```javascript\n")
	b.WriteString(bodyOther)
	b.WriteString("\n```\n\n")
}

func writeMarkdownResponse(b *strings.Builder, api map[string]any) {
	resBody := toString(api["res_body"])
	if resBody == "" {
		return
	}
	b.WriteString("\n### 返回数据\n\n")
	if toBool(api["res_body_is_json_schema"]) && toString(api["res_body_type"]) == "json" {
		writeMarkdownSchemaTable(b, resBody)
		return
	}
	b.WriteString("```javascript\n")
	b.WriteString(resBody)
	b.WriteString("\n```\n\n")
}

func writeMarkdownSchemaTable(b *strings.Builder, raw string) {
	rows := schemaRows(raw)
	if len(rows) == 0 {
		b.WriteString("```javascript\n")
		b.WriteString(raw)
		b.WriteString("\n```\n\n")
		return
	}
	b.WriteString("| 名称 | 类型 | 是否必须 | 备注 |\n")
	b.WriteString("| ------------ | ------------ | ------------ | ------------ |\n")
	for _, row := range rows {
		b.WriteString("| ")
		b.WriteString(row.Name)
		b.WriteString(" | ")
		b.WriteString(row.Type)
		b.WriteString(" | ")
		if row.Required {
			b.WriteString("是")
		} else {
			b.WriteString("否")
		}
		b.WriteString(" | ")
		b.WriteString(markdownCell(row.Desc))
		b.WriteString(" |\n")
	}
	b.WriteString("\n")
}

func requiredText(value string) string {
	if value == "1" {
		return "是"
	}
	return "否"
}

func markdownCell(value string) string {
	return strings.ReplaceAll(value, "\n", "<br/>")
}

func exportHTML(project domain.Project, cats []map[string]any, wiki *domain.Wiki) string {
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html><head><meta charset="utf-8"><title>`)
	b.WriteString(html.EscapeString(project.Name))
	b.WriteString(`</title><style>body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;color:#333;margin:0;background:#f5f7fb}.m-header{height:56px;line-height:56px;background:#32363a;color:#fff;padding:0 32px;font-size:20px}.g-doc{max-width:1080px;margin:24px auto;background:#fff;padding:32px;box-shadow:0 1px 4px rgba(0,0,0,.08)}h1,h2,h3{font-weight:500}h1{font-size:30px}h2{border-bottom:1px solid #eee;padding-bottom:12px;margin-top:36px}h3{margin-top:28px}table{border-collapse:collapse;width:100%;margin:12px 0 22px}th,td{border:1px solid #e9e9e9;padding:10px 12px;text-align:left;vertical-align:top}th{background:#fafafa}pre{background:#f6f8fa;border:1px solid #e9e9e9;border-radius:4px;padding:12px;overflow:auto}code{font-family:Menlo,Consolas,monospace}.muted{color:#777}.kv{margin:8px 0}</style></head><body>`)
	b.WriteString(`<div class="m-header">YAPI 接口文档</div><main class="g-doc">`)
	b.WriteString(`<h1 class="curproject-name">`)
	b.WriteString(html.EscapeString(project.Name))
	b.WriteString(`</h1>`)
	if project.Desc != "" {
		b.WriteString(`<p>`)
		b.WriteString(html.EscapeString(project.Desc))
		b.WriteString(`</p>`)
	}
	if wiki != nil && wiki.Desc != "" {
		b.WriteString(`<section><h2>公共信息</h2><p>`)
		b.WriteString(html.EscapeString(wiki.Desc))
		b.WriteString(`</p></section>`)
	}
	for _, cat := range cats {
		b.WriteString(`<section><h2>`)
		b.WriteString(html.EscapeString(toString(cat["name"])))
		b.WriteString(`</h2>`)
		if desc := toString(cat["desc"]); desc != "" {
			b.WriteString(`<p class="muted">`)
			b.WriteString(html.EscapeString(desc))
			b.WriteString(`</p>`)
		}
		list, _ := cat["list"].([]map[string]any)
		for _, api := range list {
			writeHTMLInterface(&b, project, api)
		}
		b.WriteString(`</section>`)
	}
	b.WriteString(`</main></body></html>`)
	return b.String()
}

func writeHTMLInterface(b *strings.Builder, project domain.Project, api map[string]any) {
	b.WriteString(`<article><h3>`)
	b.WriteString(html.EscapeString(toString(api["title"])))
	b.WriteString(`</h3>`)
	b.WriteString(`<div class="kv"><strong>Path：</strong> `)
	b.WriteString(html.EscapeString(joinYapiPath(project.BasePath, toString(api["path"]))))
	b.WriteString(`</div><div class="kv"><strong>Method：</strong> `)
	b.WriteString(html.EscapeString(toString(api["method"])))
	b.WriteString(`</div>`)
	if desc := toString(api["desc"]); desc != "" {
		b.WriteString(`<div class="kv"><strong>接口描述：</strong><p>`)
		b.WriteString(html.EscapeString(desc))
		b.WriteString(`</p></div>`)
	}
	b.WriteString(`<h3>请求参数</h3>`)
	writeHTMLKeyValueTable(b, "Headers", []string{"参数名称", "参数值", "是否必须", "示例", "备注"}, asInterfaceKeyValues(api["req_headers"]), true)
	writeHTMLSimpleParamTable(b, asInterfaceSimpleParams(api["req_params"]))
	writeHTMLKeyValueTable(b, "Query", []string{"参数名称", "是否必须", "示例", "备注"}, asInterfaceKeyValues(api["req_query"]), false)
	writeHTMLBody(b, api)
	writeHTMLResponse(b, api)
	b.WriteString(`</article>`)
}

func writeHTMLKeyValueTable(b *strings.Builder, title string, headers []string, rows []domain.InterfaceKeyValue, includeValue bool) {
	if len(rows) == 0 {
		return
	}
	b.WriteString(`<p><strong>`)
	b.WriteString(html.EscapeString(title))
	b.WriteString(`</strong></p><table><thead><tr>`)
	for _, header := range headers {
		b.WriteString(`<th>`)
		b.WriteString(html.EscapeString(header))
		b.WriteString(`</th>`)
	}
	b.WriteString(`</tr></thead><tbody>`)
	for _, row := range rows {
		b.WriteString(`<tr><td>`)
		b.WriteString(html.EscapeString(row.Name))
		b.WriteString(`</td>`)
		if includeValue {
			b.WriteString(`<td>`)
			b.WriteString(html.EscapeString(row.Value))
			b.WriteString(`</td>`)
		}
		b.WriteString(`<td>`)
		b.WriteString(requiredText(row.Required))
		b.WriteString(`</td><td>`)
		b.WriteString(html.EscapeString(row.Example))
		b.WriteString(`</td><td>`)
		b.WriteString(html.EscapeString(row.Desc))
		b.WriteString(`</td></tr>`)
	}
	b.WriteString(`</tbody></table>`)
}

func writeHTMLSimpleParamTable(b *strings.Builder, rows []domain.InterfaceSimpleParam) {
	if len(rows) == 0 {
		return
	}
	b.WriteString(`<p><strong>路径参数</strong></p><table><thead><tr><th>参数名称</th><th>示例</th><th>备注</th></tr></thead><tbody>`)
	for _, row := range rows {
		b.WriteString(`<tr><td>`)
		b.WriteString(html.EscapeString(row.Name))
		b.WriteString(`</td><td>`)
		b.WriteString(html.EscapeString(row.Example))
		b.WriteString(`</td><td>`)
		b.WriteString(html.EscapeString(row.Desc))
		b.WriteString(`</td></tr>`)
	}
	b.WriteString(`</tbody></table>`)
}

func writeHTMLBody(b *strings.Builder, api map[string]any) {
	bodyType := toString(api["req_body_type"])
	form := asInterfaceKeyValues(api["req_body_form"])
	bodyOther := toString(api["req_body_other"])
	if bodyType == "form" && len(form) > 0 {
		writeHTMLBodyFormTable(b, form)
		return
	}
	if bodyOther == "" {
		return
	}
	b.WriteString(`<p><strong>Body</strong></p><pre><code>`)
	if toBool(api["req_body_is_json_schema"]) {
		b.WriteString(`</code></pre>`)
		writeHTMLSchemaTable(b, bodyOther)
		return
	}
	b.WriteString(html.EscapeString(bodyOther))
	b.WriteString(`</code></pre>`)
}

func writeHTMLBodyFormTable(b *strings.Builder, rows []domain.InterfaceKeyValue) {
	b.WriteString(`<p><strong>Body</strong></p><table><thead><tr><th>参数名称</th><th>参数类型</th><th>是否必须</th><th>示例</th><th>备注</th></tr></thead><tbody>`)
	for _, row := range rows {
		b.WriteString(`<tr><td>`)
		b.WriteString(html.EscapeString(row.Name))
		b.WriteString(`</td><td>`)
		b.WriteString(html.EscapeString(row.Type))
		b.WriteString(`</td><td>`)
		b.WriteString(requiredText(row.Required))
		b.WriteString(`</td><td>`)
		b.WriteString(html.EscapeString(row.Example))
		b.WriteString(`</td><td>`)
		b.WriteString(html.EscapeString(row.Desc))
		b.WriteString(`</td></tr>`)
	}
	b.WriteString(`</tbody></table>`)
}

func writeHTMLResponse(b *strings.Builder, api map[string]any) {
	resBody := toString(api["res_body"])
	if resBody == "" {
		return
	}
	b.WriteString(`<h3>返回数据</h3>`)
	if toBool(api["res_body_is_json_schema"]) && toString(api["res_body_type"]) == "json" {
		writeHTMLSchemaTable(b, resBody)
		return
	}
	b.WriteString(`<pre><code>`)
	b.WriteString(html.EscapeString(resBody))
	b.WriteString(`</code></pre>`)
}

type schemaRow struct {
	Name     string
	Type     string
	Required bool
	Desc     string
}

func schemaRows(raw string) []schemaRow {
	schema := parseJSONObject(raw)
	if schema == nil {
		return nil
	}
	props, _ := schema["properties"].(map[string]any)
	if len(props) == 0 {
		return nil
	}
	required := map[string]bool{}
	if list, ok := schema["required"].([]any); ok {
		for _, item := range list {
			required[toString(item)] = true
		}
	}
	rows := make([]schemaRow, 0, len(props))
	for name, value := range props {
		prop, _ := value.(map[string]any)
		rows = append(rows, schemaRow{
			Name:     name,
			Type:     toString(prop["type"]),
			Required: required[name],
			Desc:     firstString(prop["description"], prop["desc"]),
		})
	}
	return rows
}

func writeHTMLSchemaTable(b *strings.Builder, raw string) {
	rows := schemaRows(raw)
	if len(rows) == 0 {
		b.WriteString(`<pre><code>`)
		b.WriteString(html.EscapeString(raw))
		b.WriteString(`</code></pre>`)
		return
	}
	b.WriteString(`<table class="schema-table"><thead><tr><th>名称</th><th>类型</th><th>是否必须</th><th>备注</th></tr></thead><tbody>`)
	for _, row := range rows {
		b.WriteString(`<tr><td>`)
		b.WriteString(html.EscapeString(row.Name))
		b.WriteString(`</td><td>`)
		b.WriteString(html.EscapeString(row.Type))
		b.WriteString(`</td><td>`)
		if row.Required {
			b.WriteString("是")
		} else {
			b.WriteString("否")
		}
		b.WriteString(`</td><td>`)
		b.WriteString(html.EscapeString(row.Desc))
		b.WriteString(`</td></tr>`)
	}
	b.WriteString(`</tbody></table>`)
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

func firstString(values ...any) string {
	for _, value := range values {
		if s := toString(value); s != "" {
			return s
		}
	}
	return ""
}

func toBool(value any) bool {
	if b, ok := value.(bool); ok {
		return b
	}
	return false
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
