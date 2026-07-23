package doc

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

var headingRE = regexp.MustCompile(`(?m)^(#{1,6})\s+(.+)$`)

func ExportHTML(title string, docs []DocItem) string {
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html><head><meta charset="utf-8"><title>`)
	b.WriteString(html.EscapeString(title))
	b.WriteString(`</title>`)
	writeDocsHTMLStyle(&b)
	b.WriteString(`</head><body><div class="m-header"><h1 class="title">ApiMind Docs</h1></div><div class="g-doc">`)
	writeDocsHTMLNav(&b, docs)
	b.WriteString(`<main id="right" class="content-right">`)
	b.WriteString(`<h1 class="curproject-name">`)
	b.WriteString(html.EscapeString(title))
	b.WriteString(`</h1>`)
	for _, item := range docs {
		b.WriteString(`<article><h1 id="doc-`)
		b.WriteString(strconv.FormatInt(item.ID, 10))
		b.WriteString(`">`)
		b.WriteString(html.EscapeString(item.Title))
		b.WriteString(`</h1>`)
		b.WriteString(renderMarkdown(item.ContentMD))
		b.WriteString(`</article>`)
	}
	b.WriteString(`</main></div>`)
	writeDocsHTMLScript(&b)
	b.WriteString(`</body></html>`)
	return b.String()
}

func writeDocsHTMLStyle(b *strings.Builder) {
	b.WriteString(`<style>html,body,h1,h2,h3,h4,h5,h6,p,blockquote{margin:0;padding:0;font-weight:normal;-webkit-font-smoothing:antialiased}*{box-sizing:border-box}body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"Helvetica Neue",Helvetica,"PingFang SC","Hiragino Sans GB","Microsoft YaHei",SimSun,sans-serif;font-size:13px;line-height:25px;color:#393838;background:#fff}a{color:#34495e;text-decoration:none}.m-header{background:#32363a;height:56px;line-height:56px;padding-left:60px;position:fixed;z-index:9;top:0;left:0;right:0}.m-header .title{font-size:22px;color:#fff;font-weight:normal;margin:0;padding:0;line-height:56px}.g-doc{margin-top:56px;padding-top:24px;display:flex}.table-of-contents{position:fixed;top:61px;left:0;bottom:0;overflow:auto;width:260px;background:#fff;border-right:1px solid #eee}.table-of-contents ul{list-style:none;margin:0;padding:0}.table-of-contents li{padding-left:20px}.table-of-contents a{padding:4px 10px 4px 0;display:block;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;border-left:3px solid transparent}.table-of-contents a.active{background:#e8f7f0;color:#13aa70;border-left-color:#59d69d;font-weight:500}.content-right{max-width:860px;margin-left:290px;padding-left:70px;padding-right:40px;flex-grow:1}.content-right h1{color:#2c3e50;font-weight:600;margin-bottom:16px;font-size:32px;padding-bottom:16px;border-bottom:1px solid #ddd;line-height:50px}.content-right h2{font-size:26px;margin:24px 0 12px}.content-right h3{font-size:20px;margin:20px 0 10px;border-left:3px solid #59d69d;padding-left:8px}.content-right p{margin:0 0 12px}.content-right pre{display:block;padding:14px;margin:0 0 18px;line-height:16px;font-size:12px;border:1px solid #d9d9d9;white-space:pre-wrap;background:#f6f6f6}.content-right code{font-family:Monaco,Andale Mono,Courier New,monospace;background:#fee9cc;padding:1px 3px;border-radius:3px}.curproject-name{font-size:42px}@media(max-width:900px){.g-doc{display:block;padding:16px}.table-of-contents{position:static;width:auto;max-height:260px;border:1px solid #eee;margin-bottom:24px}.content-right{max-width:none;margin-left:0;padding:0}}</style>`)
}

func writeDocsHTMLNav(b *strings.Builder, docs []DocItem) {
	b.WriteString(`<nav class="table-of-contents"><ul>`)
	for _, item := range docs {
		b.WriteString(`<li><a href="#doc-`)
		b.WriteString(strconv.FormatInt(item.ID, 10))
		b.WriteString(`">`)
		b.WriteString(html.EscapeString(item.Title))
		b.WriteString(`</a></li>`)
	}
	b.WriteString(`</ul></nav>`)
}

func writeDocsHTMLScript(b *strings.Builder) {
	b.WriteString(`<script>(function(){var links=[].slice.call(document.querySelectorAll(".table-of-contents a"));function setActive(hash){links.forEach(function(link){link.classList.toggle("active",link.getAttribute("href")===hash)})}links.forEach(function(link){link.addEventListener("click",function(){setActive(link.getAttribute("href"))})});if(location.hash){setActive(location.hash)}else if(links[0]){setActive(links[0].getAttribute("href"))}})();</script>`)
}

func renderMarkdown(raw string) string {
	escaped := html.EscapeString(raw)
	escaped = headingRE.ReplaceAllStringFunc(escaped, func(line string) string {
		matches := headingRE.FindStringSubmatch(line)
		if len(matches) != 3 {
			return line
		}
		level := len(matches[1])
		text := strings.TrimSpace(matches[2])
		return fmt.Sprintf("<h%d>%s</h%d>", level, text, level)
	})
	parts := strings.Split(escaped, "\n\n")
	for i, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" || strings.HasPrefix(trimmed, "<h") {
			parts[i] = trimmed
			continue
		}
		parts[i] = "<p>" + strings.ReplaceAll(trimmed, "\n", "<br>") + "</p>"
	}
	return strings.Join(parts, "\n")
}
