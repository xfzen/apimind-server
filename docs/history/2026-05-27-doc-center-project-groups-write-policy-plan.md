> Historical migration copy. Original path: `docs/superpowers/plans/2026-05-27-doc-center-project-groups-write-policy.md`. Parent source baseline: `19d6d428f544bb2da94337d6613a697e0c67819c`.

# Doc Center Project Groups Write Policy Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add workspace doc-center default groups (`Public`, `Templates`, and one group per normal project) and restrict MCP doc writes to `Public`, `Templates`, or the caller-declared bound project group.

**Architecture:** Keep docs stored as `domain.Doc` under the existing workspace docs project (`kind=docs`). Add idempotent doc-group synchronization to `internal/service/doc`, and keep write-boundary enforcement in the MCP `upsert_doc` path so Web UI manual writes retain existing behavior. The local `apimind-contract.yaml` remains agent-side truth; MCP receives `bound_project` and validates it against the workspace and target group.

**Tech Stack:** Go, go-zero, Mongo persistence repositories, ApiMind MCP tools, Markdown Skill docs.

---

## File Structure

- Modify `apimind/internal/service/doc/types.go`
  - Add doc group constants and extend `ProjectStore` with `ListByGroup`.
- Modify `apimind/internal/service/doc/service.go`
  - Add idempotent `EnsureWorkspaceDocGroups`.
  - Call it from `EnsureWorkspaceProject`.
  - Add helpers for normal project kind, reserved group conflict, group slug, and top-level doc group creation/update.
- Modify `apimind/internal/service/doc/service_test.go`
  - Add tests for default groups, project groups, idempotency, ignored system projects, and reserved-name conflicts.
  - Extend fake project store with `ListByGroup`.
- Modify `apimind/internal/mcp/tools.go`
  - Add `bound_project` to `upsertDocInput`.
  - Ensure doc groups before write.
  - Validate target group by resolved title, not slug alone.
  - Expose project `kind` in MCP project outputs so agents can distinguish normal projects from doc/template projects.
- Modify `apimind/internal/contract/types.go`
  - Add `Kind` to `contract.Project` so MCP can reject non-business bound projects.
- Modify `apimind/internal/contract/service.go`
  - Map `domain.Project.Kind` into `contract.Project`.
- Create `apimind/internal/mcp/doc_policy_test.go`
  - Unit tests for target doc group policy helpers.
- Modify `apimind/internal/mcp/server_test.go`
  - Update MCP schema test to require `bound_project`.
- Modify `docs/skills/apimind/skills/apimind-contract/SKILL.md`
  - Add doc-center write boundary rules and required `bound_project`.
- Modify `docs/skills/apimind/skills/apimind-project-config/SKILL.md`
  - Explain that local `apimind-contract.yaml` controls doc-center write boundary.

## Task 0: Working Tree Preflight

**Files:**
- No files modified.

- [ ] **Step 1: Check the working tree before task commits**

Run from repo root:

```bash
git status --short
```

Expected before running the task commit steps below:

- either a clean working tree;
- or only intentional changes for this implementation plan.

If the output contains unrelated or earlier-session changes, do not run the task `git add`/`git commit` commands yet. First commit the existing baseline separately, or ask the human owner which files belong to this plan. This prevents Task 2/4/5 commits from accidentally mixing existing MCP, API, or skill changes into the doc-center write-policy commits.

## Task 1: Doc Group Service Tests

**Files:**
- Modify: `apimind/internal/service/doc/service_test.go`

- [ ] **Step 1: Extend the fake project store with workspace project listing**

In `apimind/internal/service/doc/service_test.go`, add this method below `fakeProjectStore.FindByGroupAndKind`:

```go
func (s *fakeProjectStore) ListByGroup(_ context.Context, groupID int64) ([]domain.Project, error) {
	out := []domain.Project{}
	for _, item := range s.items {
		if item.GroupID == groupID {
			out = append(out, *item)
		}
	}
	return out, nil
}
```

- [ ] **Step 2: Write failing tests for default and project groups**

Append these tests to `apimind/internal/service/doc/service_test.go`:

```go
func TestEnsureWorkspaceProjectCreatesDefaultAndProjectGroups(t *testing.T) {
	store := newFakeDocStore()
	svc := testService(store)

	project, code, msg, err := svc.EnsureWorkspaceProject(context.Background(), 10, Actor{UID: 1, ScopeRole: RoleOwner})
	if err != nil || code != 0 {
		t.Fatalf("EnsureWorkspaceProject() code=%d msg=%q err=%v", code, msg, err)
	}

	items, err := store.ListByScope(context.Background(), 10, project.ID)
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]domain.Doc{}
	for _, item := range items {
		if item.ParentID == 0 {
			got[item.Title] = item
		}
	}

	for _, title := range []string{DocGroupPublicTitle, DocGroupTemplatesTitle, "apimind"} {
		item, ok := got[title]
		if !ok {
			t.Fatalf("missing top-level doc group %q in %#v", title, got)
		}
		if item.DocType != DocTypeGroup {
			t.Fatalf("group %q doc_type=%q, want %q", title, item.DocType, DocTypeGroup)
		}
	}
	if got[DocGroupPublicTitle].Slug != "public" {
		t.Fatalf("Public slug=%q", got[DocGroupPublicTitle].Slug)
	}
	if got[DocGroupTemplatesTitle].Slug != "templates" {
		t.Fatalf("Templates slug=%q", got[DocGroupTemplatesTitle].Slug)
	}
	if got["apimind"].Slug != "project-20" {
		t.Fatalf("project group slug=%q", got["apimind"].Slug)
	}
}

func TestEnsureWorkspaceProjectDocGroupsAreIdempotent(t *testing.T) {
	store := newFakeDocStore()
	svc := testService(store)

	project, code, msg, err := svc.EnsureWorkspaceProject(context.Background(), 10, Actor{UID: 1, ScopeRole: RoleOwner})
	if err != nil || code != 0 {
		t.Fatalf("first EnsureWorkspaceProject() code=%d msg=%q err=%v", code, msg, err)
	}
	_, code, msg, err = svc.EnsureWorkspaceProject(context.Background(), 10, Actor{UID: 1, ScopeRole: RoleOwner})
	if err != nil || code != 0 {
		t.Fatalf("second EnsureWorkspaceProject() code=%d msg=%q err=%v", code, msg, err)
	}

	items, _ := store.ListByScope(context.Background(), 10, project.ID)
	counts := map[string]int{}
	for _, item := range items {
		if item.ParentID == 0 {
			counts[item.Title]++
		}
	}
	for _, title := range []string{DocGroupPublicTitle, DocGroupTemplatesTitle, "apimind"} {
		if counts[title] != 1 {
			t.Fatalf("group %q count=%d, want 1; all counts=%#v", title, counts[title], counts)
		}
	}
}
```

- [ ] **Step 3: Write failing tests for system project exclusion and reserved-name conflicts**

Append these tests to `apimind/internal/service/doc/service_test.go`:

```go
func TestEnsureWorkspaceProjectSkipsDocsAndTemplateProjects(t *testing.T) {
	store := newFakeDocStore()
	projectStore := &fakeProjectStore{nextID: 30, items: map[int64]*domain.Project{
		20: {ID: 20, Name: "apimind", GroupID: 10, Kind: ""},
		21: {ID: 21, Name: "工作区文档", GroupID: 10, Kind: ProjectKindWorkspaceDocs},
		22: {ID: 22, Name: "_templates", GroupID: 10, Kind: "template"},
	}}
	svc := NewService(Deps{
		Docs: store,
		Groups: fakeGroupStore{items: map[int64]*domain.Group{
			10: {ID: 10, Name: "mydev", Members: []domain.GroupMember{{UID: 1, Role: RoleOwner}}},
		}},
		Projects: projectStore,
	})

	project, code, msg, err := svc.EnsureWorkspaceProject(context.Background(), 10, Actor{UID: 1, ScopeRole: RoleOwner})
	if err != nil || code != 0 {
		t.Fatalf("EnsureWorkspaceProject() code=%d msg=%q err=%v", code, msg, err)
	}

	items, _ := store.ListByScope(context.Background(), 10, project.ID)
	titles := map[string]bool{}
	for _, item := range items {
		if item.ParentID == 0 {
			titles[item.Title] = true
		}
	}
	if titles["工作区文档"] || titles["_templates"] {
		t.Fatalf("system projects should not create doc groups: %#v", titles)
	}
	if !titles["apimind"] {
		t.Fatalf("normal project group missing: %#v", titles)
	}
}

func TestEnsureWorkspaceProjectRejectsReservedProjectGroupNames(t *testing.T) {
	for _, name := range []string{DocGroupPublicTitle, DocGroupTemplatesTitle} {
		store := newFakeDocStore()
		svc := NewService(Deps{
			Docs: store,
			Groups: fakeGroupStore{items: map[int64]*domain.Group{
				10: {ID: 10, Name: "mydev", Members: []domain.GroupMember{{UID: 1, Role: RoleOwner}}},
			}},
			Projects: &fakeProjectStore{nextID: 30, items: map[int64]*domain.Project{
				20: {ID: 20, Name: name, GroupID: 10, Kind: ""},
			}},
		})

		_, code, msg, err := svc.EnsureWorkspaceProject(context.Background(), 10, Actor{UID: 1, ScopeRole: RoleOwner})
		if err != nil {
			t.Fatalf("EnsureWorkspaceProject(%q) err=%v", name, err)
		}
		if code == 0 || !strings.Contains(msg, "系统文档分组冲突") {
			t.Fatalf("EnsureWorkspaceProject(%q) code=%d msg=%q", name, code, msg)
		}
	}
}

func TestEnsureWorkspaceProjectUpdatesProjectGroupTitleWhenProjectRenamed(t *testing.T) {
	store := &fakeDocStore{nextID: 10, items: map[int64]*domain.Doc{
		1: {
			ID:          1,
			WorkspaceID: 10,
			ProjectID:   30,
			ParentID:    0,
			Title:       "old-apimind",
			Slug:        "project-20",
			DocType:     DocTypeGroup,
		},
	}}
	svc := NewService(Deps{
		Docs: store,
		Groups: fakeGroupStore{items: map[int64]*domain.Group{
			10: {ID: 10, Name: "mydev", Members: []domain.GroupMember{{UID: 1, Role: RoleOwner}}},
		}},
		Projects: &fakeProjectStore{nextID: 40, items: map[int64]*domain.Project{
			20: {ID: 20, Name: "apimind", GroupID: 10, Kind: ""},
			30: {ID: 30, Name: WorkspaceDocsProjectName, GroupID: 10, Kind: ProjectKindWorkspaceDocs},
		}},
	})

	project, code, msg, err := svc.EnsureWorkspaceProject(context.Background(), 10, Actor{UID: 1, ScopeRole: RoleOwner})
	if err != nil || code != 0 {
		t.Fatalf("EnsureWorkspaceProject() code=%d msg=%q err=%v", code, msg, err)
	}

	items, _ := store.ListByScope(context.Background(), 10, project.ID)
	for _, item := range items {
		if item.Slug == "project-20" {
			if item.Title != "apimind" {
				t.Fatalf("renamed project group title=%q, want apimind", item.Title)
			}
			return
		}
	}
	t.Fatal("project group slug project-20 not found")
}
```

- [ ] **Step 4: Run tests and verify failure**

Run:

```bash
go test ./internal/service/doc -run 'TestEnsureWorkspaceProject' -count=1
```

Expected: build fails because `DocGroupPublicTitle`, `DocGroupTemplatesTitle`, `DocTypeGroup`, `ProjectStore.ListByGroup`, and project-group rename handling are not implemented.

## Task 2: Doc Group Service Implementation

**Files:**
- Modify: `apimind/internal/service/doc/types.go`
- Modify: `apimind/internal/service/doc/service.go`
- Modify: `apimind/internal/service/doc/service_test.go`

- [ ] **Step 1: Add constants and project list dependency**

In `apimind/internal/service/doc/types.go`, replace the current const block with:

```go
const (
	DocTypeMarkdown          = "markdown"
	DocTypeGroup             = "group"
	ProjectKindWorkspaceDocs = "docs"
	WorkspaceDocsProjectName = "工作区文档"
	DocGroupPublicTitle      = "Public"
	DocGroupTemplatesTitle   = "Templates"
	RoleAdmin                = "admin"
	RoleOwner                = "owner"
	RoleDev                  = "dev"
	RoleGuest                = "guest"
)
```

In the same file, update `ProjectStore` to:

```go
type ProjectStore interface {
	Get(ctx context.Context, id int64) (*domain.Project, error)
	FindByGroupAndKind(ctx context.Context, groupID int64, kind string) (*domain.Project, error)
	ListByGroup(ctx context.Context, groupID int64) ([]domain.Project, error)
	Create(ctx context.Context, project *domain.Project) error
}
```

- [ ] **Step 2: Implement group ensure call in `EnsureWorkspaceProject`**

In `apimind/internal/service/doc/service.go`, update both existing-project and newly-created-project paths inside `EnsureWorkspaceProject`:

```go
	if project != nil {
		if code, msg, err := s.EnsureWorkspaceDocGroups(ctx, workspaceID, project.ID, scopeActor); code != 0 || err != nil {
			return nil, code, msg, err
		}
		return project, 0, "成功！", nil
	}
```

After `s.deps.Projects.Create(ctx, project)` succeeds, add:

```go
	if code, msg, err := s.EnsureWorkspaceDocGroups(ctx, workspaceID, project.ID, scopeActor); code != 0 || err != nil {
		return nil, code, msg, err
	}
```

- [ ] **Step 3: Add doc group synchronization helpers**

In `apimind/internal/service/doc/service.go`, add these helpers after `EnsureWorkspaceProject`:

```go
func (s *Service) EnsureWorkspaceDocGroups(ctx context.Context, workspaceID, docsProjectID int64, actor Actor) (int64, string, error) {
	if code, msg, err := s.validateScope(ctx, Scope{WorkspaceID: workspaceID, ProjectID: docsProjectID}); code != 0 || err != nil {
		return code, msg, err
	}
	scopeActor, err := s.actorForScope(ctx, Scope{WorkspaceID: workspaceID, ProjectID: docsProjectID}, actor)
	if err != nil {
		return 0, "", err
	}
	if code, msg := s.canWrite(scopeActor); code != 0 {
		return code, msg, nil
	}
	if s.deps.Projects == nil {
		return 500, "项目存储未初始化", nil
	}

	projects, err := s.deps.Projects.ListByGroup(ctx, workspaceID)
	if err != nil {
		return 0, "", err
	}
	for _, project := range projects {
		if !isNormalBusinessProject(project) {
			continue
		}
		if isReservedDocGroupTitle(project.Name) {
			return 400, "项目名称与系统文档分组冲突: " + project.Name, nil
		}
	}

	existing, err := s.deps.Docs.ListByScope(ctx, workspaceID, docsProjectID)
	if err != nil {
		return 0, "", err
	}
	groupsByTitle, groupsBySlug := topLevelDocGroups(existing)

	if err := s.ensureDocGroup(ctx, workspaceID, docsProjectID, groupsByTitle, groupsBySlug, DocGroupPublicTitle, "public", 10, scopeActor); err != nil {
		return 0, "", err
	}
	if err := s.ensureDocGroup(ctx, workspaceID, docsProjectID, groupsByTitle, groupsBySlug, DocGroupTemplatesTitle, "templates", 20, scopeActor); err != nil {
		return 0, "", err
	}
	for index, project := range projects {
		if !isNormalBusinessProject(project) {
			continue
		}
		if err := s.ensureDocGroup(ctx, workspaceID, docsProjectID, groupsByTitle, groupsBySlug, project.Name, projectDocGroupSlug(project.ID), 1000+int64(index), scopeActor); err != nil {
			return 0, "", err
		}
	}
	return 0, "成功！", nil
}

func topLevelDocGroups(items []domain.Doc) (map[string]domain.Doc, map[string]domain.Doc) {
	byTitle := map[string]domain.Doc{}
	bySlug := map[string]domain.Doc{}
	for _, item := range items {
		if item.ParentID == 0 && item.DeletedAt == 0 {
			byTitle[item.Title] = item
			if strings.TrimSpace(item.Slug) != "" {
				bySlug[item.Slug] = item
			}
		}
	}
	return byTitle, bySlug
}

func (s *Service) ensureDocGroup(ctx context.Context, workspaceID, docsProjectID int64, groupsByTitle, groupsBySlug map[string]domain.Doc, title, slug string, sort int64, actor Actor) error {
	if existing, ok := groupsBySlug[slug]; ok {
		updates := bson.M{}
		if existing.Title != title {
			updates["title"] = title
		}
		if existing.DocType != DocTypeGroup {
			updates["doc_type"] = DocTypeGroup
		}
		if existing.Sort != sort {
			updates["sort"] = sort
		}
		if len(updates) == 0 {
			groupsByTitle[title] = existing
			return nil
		}
		updates["updated_by"] = actor.UID
		updates["updated_at"] = time.Now().Unix()
		if err := s.deps.Docs.Update(ctx, existing.ID, updates); err != nil {
			return err
		}
		existing.Title = title
		existing.DocType = DocTypeGroup
		existing.Sort = sort
		groupsByTitle[title] = existing
		groupsBySlug[slug] = existing
		return nil
	}
	if existing, ok := groupsByTitle[title]; ok {
		updates := bson.M{}
		if existing.Slug != slug {
			updates["slug"] = slug
		}
		if existing.DocType != DocTypeGroup {
			updates["doc_type"] = DocTypeGroup
		}
		if existing.Sort != sort {
			updates["sort"] = sort
		}
		if len(updates) == 0 {
			return nil
		}
		updates["updated_by"] = actor.UID
		updates["updated_at"] = time.Now().Unix()
		return s.deps.Docs.Update(ctx, existing.ID, updates)
	}

	now := time.Now().Unix()
	item := &domain.Doc{
		WorkspaceID: workspaceID,
		ProjectID:   docsProjectID,
		ParentID:    0,
		Title:       title,
		Slug:        slug,
		ContentMD:   "",
		DocType:     DocTypeGroup,
		Sort:        sort,
		CreatedBy:   actor.UID,
		UpdatedBy:   actor.UID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.deps.Docs.Create(ctx, item); err != nil {
		return err
	}
	groupsByTitle[title] = *item
	groupsBySlug[slug] = *item
	return nil
}

func isReservedDocGroupTitle(name string) bool {
	name = strings.TrimSpace(name)
	return name == DocGroupPublicTitle || name == DocGroupTemplatesTitle
}

func isNormalBusinessProject(project domain.Project) bool {
	kind := strings.TrimSpace(project.Kind)
	return kind == "" || kind == "api"
}

func projectDocGroupSlug(projectID int64) string {
	return fmt.Sprintf("project-%d", projectID)
}
```

- [ ] **Step 4: Update fake doc store to apply `doc_type` and `sort` updates**

Confirm `fakeDocStore.Update` in `apimind/internal/service/doc/service_test.go` already handles `title`, `doc_type`, and `sort`. It does today; no code change is required for this step.

- [ ] **Step 5: Run doc service tests**

Run:

```bash
go test ./internal/service/doc -count=1
```

Expected: pass.

- [ ] **Step 6: Commit doc service group initialization**

Run:

```bash
git add apimind/internal/service/doc/types.go apimind/internal/service/doc/service.go apimind/internal/service/doc/service_test.go
git commit -m "feat(doc): initialize workspace doc groups"
```

Expected: commit succeeds.

## Task 3: MCP Doc Write Policy Tests

**Files:**
- Create: `apimind/internal/mcp/doc_policy_test.go`
- Modify: `apimind/internal/mcp/server_test.go`

- [ ] **Step 1: Add failing tests for target group policy**

Create `apimind/internal/mcp/doc_policy_test.go`:

```go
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
```

- [ ] **Step 2: Update schema test to require `bound_project`**

In `apimind/internal/mcp/server_test.go`, update `TestHandlerExposesDocCenterSchema` required fields:

```go
	for _, required := range []string{"workspace", "bound_project", "title", "content_md", "slug", "change_reason", "change_summary"} {
```

- [ ] **Step 3: Run MCP tests and verify failure**

Run:

```bash
go test ./internal/mcp -run 'TestResolveAllowedDocParent|TestHandlerExposesDocCenterSchema' -count=1
```

Expected: build fails because `resolveAllowedDocParent` and `bound_project` are not implemented.

## Task 4: MCP Doc Write Policy Implementation

**Files:**
- Modify: `apimind/internal/mcp/tools.go`
- Modify: `apimind/internal/contract/types.go`
- Modify: `apimind/internal/contract/service.go`

- [ ] **Step 1: Expose project kind in the contract project DTO**

In `apimind/internal/contract/types.go`, update `Project`:

```go
type Project struct {
	ID        int64  `json:"id"`
	SpaceID   int64  `json:"space_id"`
	Name      string `json:"name"`
	BasePath  string `json:"base_path,omitempty"`
	Desc      string `json:"desc,omitempty"`
	Kind      string `json:"kind,omitempty"`
	UpdatedAt int64  `json:"updated_at"`
}
```

In `apimind/internal/contract/service.go`, update `mapProject`:

```go
func mapProject(project domain.Project) Project {
	return Project{ID: project.ID, SpaceID: project.GroupID, Name: project.Name, BasePath: project.BasePath, Desc: project.Desc, Kind: strings.TrimSpace(project.Kind), UpdatedAt: project.UpTime}
}
```

Update MCP `projectOutput` in `apimind/internal/mcp/tools.go` so read-only project tools expose the mapped kind:

```go
type projectOutput struct {
	Workspace string `json:"workspace"`
	Project   string `json:"project"`
	BasePath  string `json:"base_path,omitempty"`
	Desc      string `json:"desc,omitempty"`
	Kind      string `json:"kind,omitempty"`
	UpdatedAt int64  `json:"updated_at"`
}
```

Update `mapProject` in `apimind/internal/mcp/tools.go`:

```go
func mapProject(workspace contract.Space, item contract.Project) projectOutput {
	return projectOutput{Workspace: workspace.Name, Project: item.Name, BasePath: item.BasePath, Desc: item.Desc, Kind: item.Kind, UpdatedAt: item.UpdatedAt}
}
```

- [ ] **Step 2: Add `bound_project` to `upsertDocInput`**

In `apimind/internal/mcp/tools.go`, update `upsertDocInput`:

```go
type upsertDocInput struct {
	Workspace    string   `json:"workspace" jsonschema:"workspace name"`
	BoundProject string   `json:"bound_project" jsonschema:"local apimind-contract.yaml project name used as the doc write boundary"`
	Title        string   `json:"title" jsonschema:"doc title"`
	Slug         string   `json:"slug,omitempty" jsonschema:"doc slug in the workspace doc center"`
	ParentTitle  string   `json:"parent_title,omitempty" jsonschema:"target first-level doc group title"`
	ParentSlug   string   `json:"parent_slug,omitempty" jsonschema:"optional target first-level doc group slug"`
	ContentMD    string   `json:"content_md" jsonschema:"Markdown document content"`
	DocType      string   `json:"doc_type,omitempty" jsonschema:"doc type, defaults to markdown"`
	Tags         []string `json:"tags,omitempty" jsonschema:"doc tags, for example template"`
	Sort         int64    `json:"sort,omitempty" jsonschema:"sort order inside the doc center"`
	changeMetaInput
}
```

- [ ] **Step 3: Add normal project and doc parent policy helpers**

In `apimind/internal/mcp/tools.go`, add these helpers near `resolveParentDoc`:

```go
func isNormalMCPProject(project contract.Project) bool {
	kind := strings.TrimSpace(project.Kind)
	return kind == "" || kind == "api"
}

func resolveAllowedDocParent(items []docsvc.DocItem, parentTitle, parentSlug, boundProject string) (docsvc.DocItem, error) {
	parentTitle = strings.TrimSpace(parentTitle)
	parentSlug = strings.TrimSpace(parentSlug)
	boundProject = strings.TrimSpace(boundProject)
	if parentTitle == "" && parentSlug == "" {
		return docsvc.DocItem{}, contract.InvalidArgument("parent_title or parent_slug is required")
	}
	if boundProject == "" {
		return docsvc.DocItem{}, contract.InvalidArgument("bound_project is required")
	}

	var byTitle *docsvc.DocItem
	var bySlug *docsvc.DocItem
	for i := range items {
		item := items[i]
		if parentTitle != "" && item.Title == parentTitle {
			cp := item
			byTitle = &cp
		}
		if parentSlug != "" && item.Slug == parentSlug {
			cp := item
			bySlug = &cp
		}
	}
	if byTitle == nil && parentTitle != "" {
		return docsvc.DocItem{}, contract.NotFound("target doc group not found: " + parentTitle)
	}
	if bySlug == nil && parentSlug != "" {
		return docsvc.DocItem{}, contract.NotFound("target doc group slug not found: " + parentSlug)
	}
	if byTitle != nil && bySlug != nil && byTitle.ID != bySlug.ID {
		return docsvc.DocItem{}, contract.InvalidArgument("parent_title and parent_slug must resolve to the same doc group")
	}

	target := byTitle
	if target == nil {
		target = bySlug
	}
	if target == nil {
		return docsvc.DocItem{}, contract.NotFound("target doc group not found")
	}
	if target.ParentID != 0 || target.DocType != docsvc.DocTypeGroup {
		return docsvc.DocItem{}, contract.InvalidArgument("target parent must be a first-level doc group")
	}
	if !allowedDocGroupTitle(target.Title, boundProject) {
		return docsvc.DocItem{}, contract.PermissionDenied("target doc group is not allowed for bound project: " + target.Title)
	}
	return *target, nil
}

func allowedDocGroupTitle(title, boundProject string) bool {
	title = strings.TrimSpace(title)
	boundProject = strings.TrimSpace(boundProject)
	return title == docsvc.DocGroupPublicTitle || title == docsvc.DocGroupTemplatesTitle || title == boundProject
}
```

- [ ] **Step 4: Enforce `bound_project` inside `upsert_doc`**

In `upsert_doc` handler in `apimind/internal/mcp/tools.go`, after resolving `workspace, project`, add:

```go
		bound, err := resolveProject(ctx, contracts, rc, in.Workspace, in.BoundProject)
		if err != nil {
			return nil, upsertDocOutput{}, err
		}
		if bound.Workspace.ID != workspace.ID {
			return nil, upsertDocOutput{}, contract.PermissionDenied("bound_project does not belong to workspace")
		}
		if !isNormalMCPProject(bound.Project) {
			return nil, upsertDocOutput{}, contract.PermissionDenied("bound_project must be a normal project")
		}
		if code, msg, err := mustDocService(docs).EnsureWorkspaceDocGroups(ctx, workspace.ID, project.ID, docActor(rc)); code != 0 || err != nil {
			if err != nil {
				return nil, upsertDocOutput{}, err
			}
			return nil, upsertDocOutput{}, serviceCodeError(code, msg)
		}
```

- [ ] **Step 5: Replace current parent resolution in `upsert_doc`**

Replace:

```go
		parentID, parentName, err := resolveParentDoc(items, in.ParentSlug, in.ParentTitle)
```

with:

```go
		parent, err := resolveAllowedDocParent(items, in.ParentTitle, in.ParentSlug, in.BoundProject)
		if err != nil {
			return nil, upsertDocOutput{}, err
		}
		parentID := parent.ID
		parentName := parent.Title
```

Remove the old `if err != nil` block that followed the previous `resolveParentDoc` call.

- [ ] **Step 6: Run MCP tests**

Run:

```bash
go test ./internal/mcp -count=1
```

Expected: pass.

- [ ] **Step 7: Commit MCP policy**

Run:

```bash
git add apimind/internal/contract/types.go apimind/internal/contract/service.go apimind/internal/mcp/tools.go apimind/internal/mcp/doc_policy_test.go apimind/internal/mcp/server_test.go
git commit -m "feat(mcp): restrict doc writes to bound project groups"
```

Expected: commit succeeds.

## Task 5: Skill Updates

**Files:**
- Modify: `docs/skills/apimind/skills/apimind-contract/SKILL.md`
- Modify: `docs/skills/apimind/skills/apimind-project-config/SKILL.md`

- [ ] **Step 1: Update contract skill doc write rules**

In `docs/skills/apimind/skills/apimind-contract/SKILL.md`, update the Template Document Workflow section to include these bullets:

```markdown
For doc or template-doc writes:

- Read root `apimind-contract.yaml` first.
- Use `apimind.workspace` as MCP `workspace`.
- Use `apimind.project` as MCP `bound_project`.
- Write only to these doc-center first-level groups:
  - `Public`
  - `Templates`
  - the exact `apimind.project` value from local config
- Pass `parent_title` explicitly. Prefer title over slug for write routing.
- Do not write if `apimind-contract.yaml` is missing or does not contain both workspace and project.
- Do not write to another project group, even if the MCP server can see it.
```

- [ ] **Step 2: Update project config skill**

In `docs/skills/apimind/skills/apimind-project-config/SKILL.md`, add this paragraph under Workspace Docs And Templates:

```markdown
The root `apimind-contract.yaml` project name also acts as the doc-center write boundary for MCP doc writes. Agents should not ask users to manually configure doc group mappings. `Public`, `Templates`, and the bound project group are created by ApiMind.
```

- [ ] **Step 3: Verify skill text**

Run:

```bash
rg -n "bound_project|Public|Templates|list_templates|update_template" docs/skills/apimind
```

Expected:

- `bound_project`, `Public`, and `Templates` appear in the skill docs.
- `list_templates` and `update_template` do not appear.

- [ ] **Step 4: Commit skill updates**

Run:

```bash
git add docs/skills/apimind/skills/apimind-contract/SKILL.md docs/skills/apimind/skills/apimind-project-config/SKILL.md
git commit -m "docs(skills): document doc center write boundary"
```

Expected: commit succeeds.

## Task 6: Full Verification

**Files:**
- No new files.

- [ ] **Step 1: Format Go code**

Run:

```bash
gofmt -w apimind/internal/service/doc/types.go apimind/internal/service/doc/service.go apimind/internal/service/doc/service_test.go apimind/internal/mcp/tools.go apimind/internal/mcp/doc_policy_test.go apimind/internal/mcp/server_test.go
```

Expected: command exits 0.

- [ ] **Step 2: Run focused tests**

Run:

```bash
cd apimind
go test ./internal/service/doc -count=1
go test ./internal/mcp -count=1
```

Expected: both packages pass.

- [ ] **Step 3: Run backend test suite**

Run:

```bash
cd apimind
go test ./...
```

Expected: all packages pass.

- [ ] **Step 4: Run diff hygiene**

Run from repo root:

```bash
git diff --check
git status --short --branch
```

Expected:

- `git diff --check` prints nothing.
- `git status` shows only the intended files if commits were skipped, or a clean working tree if task commits were made.

- [ ] **Step 5: Manual MCP schema check**

Start the service using the repo's normal dev path, then call the MCP client tool list from Codex. Expected tool schema:

- `upsert_doc` includes `bound_project`.
- no `list_templates`, `search_templates`, `get_template`, or `update_template` tools are exposed.

If no MCP tools are exposed in the current Codex session, verify with the unit tests in Step 2 and report that live MCP schema inspection was unavailable.
