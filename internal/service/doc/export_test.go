package doc

import (
	"strings"
	"testing"
)

func TestExportSingleDocHTMLIncludesNavAndRenderedMarkdown(t *testing.T) {
	html := ExportHTML("项目 Wiki", []DocItem{
		{ID: 1, Title: "接入说明", ContentMD: "# 接入说明\n\n## 鉴权\n\n使用 token。", ParentID: 0, Sort: 1},
	})
	if !strings.Contains(html, `<nav class="table-of-contents">`) {
		t.Fatalf("missing navigation:\n%s", html)
	}
	if !strings.Contains(html, "接入说明") || !strings.Contains(html, "鉴权") {
		t.Fatalf("missing markdown headings:\n%s", html)
	}
	if !strings.Contains(html, `class="content-right"`) {
		t.Fatalf("missing content area:\n%s", html)
	}
}

func TestExportHTMLDoesNotRenderUnsafeScript(t *testing.T) {
	html := ExportHTML("安全测试", []DocItem{
		{ID: 1, Title: "脚本", ContentMD: `<script>alert(1)</script>`},
	})
	if strings.Contains(html, "<script>alert(1)</script>") {
		t.Fatalf("unsafe script should be escaped:\n%s", html)
	}
}
