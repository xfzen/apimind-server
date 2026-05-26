package export

import (
	"context"
	"encoding/json"
	"html"
	"strconv"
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
	b.WriteString(`</title>`)
	writeHTMLStyle(&b)
	b.WriteString(`</head><body>`)
	b.WriteString(`<div class="m-header"><a href="#"><h1 class="title">YAPI 接口文档</h1></a><div class="nav"><a href="https://hellosean1025.github.io/yapi/">YApi</a></div></div>`)
	b.WriteString(`<div class="g-doc">`)
	writeHTMLNav(&b, cats)
	b.WriteString(`<main id="right" class="content-right">`)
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
	for catIndex, cat := range cats {
		b.WriteString(`<section><h1 id="`)
		b.WriteString(anchorID("cat", catIndex))
		b.WriteString(`">`)
		b.WriteString(html.EscapeString(toString(cat["name"])))
		b.WriteString(`</h1>`)
		if desc := toString(cat["desc"]); desc != "" {
			b.WriteString(`<p class="muted">`)
			b.WriteString(html.EscapeString(desc))
			b.WriteString(`</p>`)
		}
		list, _ := cat["list"].([]map[string]any)
		for apiIndex, api := range list {
			writeHTMLInterface(&b, project, api, anchorID("api", catIndex, apiIndex))
		}
		b.WriteString(`</section>`)
	}
	b.WriteString(`<footer class="m-footer"><p>Build by <a href="https://ymfe.org/">YMFE</a>.</p></footer>`)
	b.WriteString(`</main></div>`)
	writeHTMLScript(&b)
	b.WriteString(`</body></html>`)
	return b.String()
}

func writeHTMLStyle(b *strings.Builder) {
	b.WriteString(`<style>html,body,h1,h2,h3,h4,h5,h6,p,blockquote{margin:0;padding:0;font-weight:normal;-webkit-font-smoothing:antialiased}*{box-sizing:border-box;-webkit-print-color-adjust:exact}body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"Helvetica Neue",Helvetica,"PingFang SC","Hiragino Sans GB","Microsoft YaHei",SimSun,sans-serif;font-size:13px;line-height:25px;color:#393838;position:relative;background:#fff}::-webkit-scrollbar{width:6px;height:6px}::-webkit-scrollbar-track{background:rgba(0,0,0,.1)}::-webkit-scrollbar-thumb{border-radius:4px;background:rgba(0,0,0,.2)}a,a:link,a:visited{color:#34495e;text-decoration:none}a:hover,a:focus{color:#59d69d;text-decoration:none}p{padding-left:10px;margin-bottom:9px}h1,h2,h3,h4,h5,h6{color:#404040;line-height:36px}h1{color:#2c3e50;font-weight:600;margin-bottom:16px;font-size:32px;padding-bottom:16px;border-bottom:1px solid #ddd;line-height:50px}h2{font-size:28px;padding-top:10px;padding-bottom:10px}h3{clear:both;font-weight:400;margin-top:20px;margin-bottom:20px;border-left:3px solid #59d69d;padding-left:8px;font-size:18px}table{margin:10px 0 15px 0;border-collapse:collapse;width:100%;display:block;overflow-x:auto}td,th{border:1px solid #ddd;padding:3px 10px;text-align:left;vertical-align:top;min-width:80px}th{padding:5px 10px;background:#fafafa;white-space:nowrap}code,pre{font-family:Monaco,Andale Mono,Courier New,monospace}code{background-color:#fee9cc;color:rgba(0,0,0,.75);padding:1px 3px;font-size:12px;border-radius:3px}pre{display:block;padding:14px;margin:0 0 18px;line-height:16px;font-size:11px;border:1px solid #d9d9d9;white-space:pre-wrap;word-wrap:break-word;background:#f6f6f6}pre code{background-color:#f6f6f6;color:#737373;font-size:11px;padding:0}.m-header{background:#32363a;height:56px;line-height:56px;padding-left:60px;display:flex;align-items:center;position:fixed;z-index:9;top:0;left:0;right:0}.m-header .title{font-size:22px;color:#fff;font-weight:normal;margin:0 0 0 16px;padding:0;line-height:56px;border:none}.m-header .nav{color:#fff;font-size:16px;position:absolute;right:32px;top:0}.m-header .nav a{color:#fff;margin-left:16px;padding:8px;transition:color .2s}.m-header .nav a:hover{color:#59d69d}.g-doc{margin-top:56px;padding-top:24px;display:flex}.table-of-contents{position:fixed;top:61px;left:0;bottom:0;overflow-x:hidden;overflow-y:auto;width:260px;padding:0 0 24px 0;background:#fff;border-right:1px solid #eee}.table-of-contents ul{overflow:auto;margin:0;height:100%;padding:0;box-sizing:border-box;list-style-type:none}.table-of-contents ul li{padding-left:20px}.table-of-contents a{padding:2px 10px 2px 0;display:block;text-decoration:none;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;border-left:3px solid transparent}.table-of-contents a.active{background:#e8f7f0;color:#13aa70;border-left-color:#59d69d;font-weight:500}.table-of-contents>ul>li>a{font-size:20px;margin-bottom:16px;margin-top:16px}.table-of-contents ul ul li{padding-left:32px}.table-of-contents ul ul a{color:#5d6d7e}.table-of-contents ul ul a.active{color:#13aa70}.content-right{max-width:860px;margin-left:290px;padding-left:70px;padding-right:40px;flex-grow:1}.content-right h1:target,.content-right h2:target,.content-right h3:target{scroll-margin-top:76px}.curproject-name{font-size:42px}.m-footer{border-top:1px solid #ddd;padding-top:16px;padding-bottom:16px}.muted{color:#777}.kv{margin:8px 0}.kv p{display:inline;padding-left:0}@media(max-width:900px){.m-header{padding-left:16px}.m-header .title{margin-left:0}.m-header .nav{display:none}.g-doc{display:block;padding:16px}.table-of-contents{position:static;width:auto;max-height:260px;border:1px solid #eee;margin-bottom:24px}.content-right{max-width:none;margin-left:0;padding:0}table{font-size:12px}.curproject-name{font-size:32px}}@media print{.m-header,.table-of-contents{display:none}.g-doc{display:block;margin-top:0;padding-top:0}.content-right{max-width:none;margin-left:0;padding:0}body,code,pre code,h1,h2,h3,h4,h5,h6{color:#000}table,pre{page-break-inside:avoid}}</style>`)
}

func writeHTMLScript(b *strings.Builder) {
	b.WriteString(`<script>(function(){var links=[].slice.call(document.querySelectorAll(".table-of-contents a"));var headings=[].slice.call(document.querySelectorAll(".content-right h1[id],.content-right h2[id]"));function setActive(hash){if(!hash)return;links.forEach(function(link){link.classList.toggle("active",link.getAttribute("href")===hash)});var active=document.querySelector(".table-of-contents a.active");if(active&&active.scrollIntoView){active.scrollIntoView({block:"nearest"})}}links.forEach(function(link){link.addEventListener("click",function(){setActive(link.getAttribute("href"))})});window.addEventListener("hashchange",function(){setActive(window.location.hash)});var ticking=false;function syncActive(){var current="";for(var i=0;i<headings.length;i++){if(headings[i].getBoundingClientRect().top<=90){current="#"+headings[i].id}else{break}}if(!current&&headings.length){current="#"+headings[0].id}setActive(current);ticking=false}window.addEventListener("scroll",function(){if(!ticking){window.requestAnimationFrame(syncActive);ticking=true}},{passive:true});if(window.location.hash){setActive(window.location.hash)}else{syncActive()}})();</script>`)
}

func writeHTMLNav(b *strings.Builder, cats []map[string]any) {
	b.WriteString(`<nav class="table-of-contents"><ul>`)
	for catIndex, cat := range cats {
		b.WriteString(`<li><a href="#`)
		b.WriteString(anchorID("cat", catIndex))
		b.WriteString(`">`)
		b.WriteString(html.EscapeString(toString(cat["name"])))
		b.WriteString(`</a>`)
		list, _ := cat["list"].([]map[string]any)
		if len(list) > 0 {
			b.WriteString(`<ul>`)
			for apiIndex, api := range list {
				b.WriteString(`<li><a href="#`)
				b.WriteString(anchorID("api", catIndex, apiIndex))
				b.WriteString(`">`)
				b.WriteString(html.EscapeString(toString(api["title"])))
				b.WriteString(`</a></li>`)
			}
			b.WriteString(`</ul>`)
		}
		b.WriteString(`</li>`)
	}
	b.WriteString(`</ul></nav>`)
}

func anchorID(prefix string, indexes ...int) string {
	var b strings.Builder
	b.WriteString(prefix)
	for _, index := range indexes {
		b.WriteString("-")
		b.WriteString(strconv.Itoa(index))
	}
	return b.String()
}

func writeHTMLInterface(b *strings.Builder, project domain.Project, api map[string]any, id string) {
	b.WriteString(`<article><h2 id="`)
	b.WriteString(html.EscapeString(id))
	b.WriteString(`">`)
	b.WriteString(html.EscapeString(toString(api["title"])))
	b.WriteString(`</h2>`)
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
	if toBool(api["req_body_is_json_schema"]) {
		b.WriteString(`<p><strong>Body</strong></p>`)
		writeHTMLSchemaTable(b, bodyOther)
		return
	}
	b.WriteString(`<p><strong>Body</strong></p><pre><code>`)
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
