package mcp

import (
	"strings"
	"testing"

	docsvc "apimind/internal/service/doc"
)

func testDocGroups() []docsvc.DocItem {
	return []docsvc.DocItem{
		{ID: 1, Title: docsvc.DocGroupPublicTitle, Slug: "public", ParentID: 0, DocType: docsvc.DocTypeGroup},
		{ID: 2, Title: docsvc.DocGroupTemplatesTitle, Slug: "templates", ParentID: 0, DocType: docsvc.DocTypeGroup},
		{ID: 3, Title: "apimind", Slug: "project-20", ParentID: 0, DocType: docsvc.DocTypeGroup},
		{ID: 4, Title: "eflogs", Slug: "project-21", ParentID: 0, DocType: docsvc.DocTypeGroup},
		{ID: 5, Title: "child", Slug: "child", ParentID: 3, DocType: docsvc.DocTypeMarkdown},
	}
}

func TestResolveAllowedDocParentAllowsReservedAndBoundProject(t *testing.T) {
	for _, title := range []string{docsvc.DocGroupPublicTitle, docsvc.DocGroupTemplatesTitle, "apimind"} {
		got, err := resolveAllowedDocParent(testDocGroups(), title, "", "apimind")
		if err != nil {
			t.Fatalf("resolveAllowedDocParent(%q) err=%v", title, err)
		}
		if got.Title != title {
			t.Fatalf("resolveAllowedDocParent(%q) title=%q", title, got.Title)
		}
	}
}

func TestResolveAllowedDocParentRejectsOtherProjectGroup(t *testing.T) {
	_, err := resolveAllowedDocParent(testDocGroups(), "eflogs", "", "apimind")
	if err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("expected not allowed error, got %v", err)
	}
}

func TestResolveAllowedDocParentRejectsChildDocSlug(t *testing.T) {
	_, err := resolveAllowedDocParent(testDocGroups(), "", "child", "apimind")
	if err == nil || !strings.Contains(err.Error(), "first-level") {
		t.Fatalf("expected first-level group error, got %v", err)
	}
}

func TestResolveAllowedDocParentRejectsMismatchedTitleAndSlug(t *testing.T) {
	_, err := resolveAllowedDocParent(testDocGroups(), docsvc.DocGroupPublicTitle, "templates", "apimind")
	if err == nil || !strings.Contains(err.Error(), "same doc group") {
		t.Fatalf("expected mismatch error, got %v", err)
	}
}

func TestResolveAllowedDocParentRequiresTarget(t *testing.T) {
	_, err := resolveAllowedDocParent(testDocGroups(), "", "", "apimind")
	if err == nil || !strings.Contains(err.Error(), "parent_title or parent_slug is required") {
		t.Fatalf("expected required target error, got %v", err)
	}
}
