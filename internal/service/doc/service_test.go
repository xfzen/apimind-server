package doc

import (
	"context"
	"strings"
	"testing"

	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

type fakeDocStore struct {
	nextID int64
	items  map[int64]*domain.Doc
}

func newFakeDocStore() *fakeDocStore {
	return &fakeDocStore{nextID: 1, items: map[int64]*domain.Doc{}}
}

func (s *fakeDocStore) ListByScope(_ context.Context, workspaceID, projectID int64) ([]domain.Doc, error) {
	out := []domain.Doc{}
	for _, item := range s.items {
		if item.WorkspaceID == workspaceID && item.ProjectID == projectID && item.DeletedAt == 0 {
			out = append(out, *item)
		}
	}
	return out, nil
}

func (s *fakeDocStore) Get(_ context.Context, id int64) (*domain.Doc, error) {
	item := s.items[id]
	if item == nil || item.DeletedAt != 0 {
		return nil, nil
	}
	cp := *item
	return &cp, nil
}

func (s *fakeDocStore) FirstByScope(_ context.Context, workspaceID, projectID int64) (*domain.Doc, error) {
	for _, item := range s.items {
		if item.WorkspaceID == workspaceID && item.ProjectID == projectID && item.DeletedAt == 0 {
			cp := *item
			return &cp, nil
		}
	}
	return nil, nil
}

func (s *fakeDocStore) Create(_ context.Context, item *domain.Doc) error {
	item.ID = s.nextID
	s.nextID++
	cp := *item
	s.items[item.ID] = &cp
	return nil
}

func (s *fakeDocStore) Update(_ context.Context, id int64, updates bson.M) error {
	item := s.items[id]
	if item == nil {
		return nil
	}
	if v, ok := updates["title"].(string); ok {
		item.Title = v
	}
	if v, ok := updates["slug"].(string); ok {
		item.Slug = v
	}
	if v, ok := updates["content_md"].(string); ok {
		item.ContentMD = v
	}
	if v, ok := updates["doc_type"].(string); ok {
		item.DocType = v
	}
	if v, ok := updates["tags"].([]string); ok {
		item.Tags = v
	}
	if v, ok := updates["parent_id"].(int64); ok {
		item.ParentID = v
	}
	if v, ok := updates["sort"].(int64); ok {
		item.Sort = v
	}
	if v, ok := updates["updated_by"].(int64); ok {
		item.UpdatedBy = v
	}
	if v, ok := updates["updated_at"].(int64); ok {
		item.UpdatedAt = v
	}
	return nil
}

func (s *fakeDocStore) SoftDelete(_ context.Context, id, deletedAt int64) error {
	if item := s.items[id]; item != nil {
		item.DeletedAt = deletedAt
	}
	return nil
}

type fakeGroupStore struct{ items map[int64]*domain.Group }

func (s fakeGroupStore) Get(_ context.Context, id int64) (*domain.Group, error) {
	return s.items[id], nil
}

type fakeProjectStore struct {
	nextID int64
	items  map[int64]*domain.Project
}

func (s *fakeProjectStore) Get(_ context.Context, id int64) (*domain.Project, error) {
	return s.items[id], nil
}

func (s *fakeProjectStore) FindByGroupAndKind(_ context.Context, groupID int64, kind string) (*domain.Project, error) {
	for _, item := range s.items {
		if item.GroupID == groupID && item.Kind == kind {
			return item, nil
		}
	}
	return nil, nil
}

func (s *fakeProjectStore) ListByGroup(_ context.Context, groupID int64) ([]domain.Project, error) {
	out := []domain.Project{}
	for _, item := range s.items {
		if item.GroupID == groupID {
			out = append(out, *item)
		}
	}
	return out, nil
}

func (s *fakeProjectStore) Create(_ context.Context, project *domain.Project) error {
	if project.ID == 0 {
		project.ID = s.nextID
		s.nextID++
	}
	cp := *project
	s.items[project.ID] = &cp
	return nil
}

type fakeWikiStore struct{ items map[int64]*domain.Wiki }

func (s fakeWikiStore) Get(_ context.Context, projectID int64) (*domain.Wiki, error) {
	return s.items[projectID], nil
}

func testService(store *fakeDocStore) *Service {
	return NewService(Deps{
		Docs: store,
		Groups: fakeGroupStore{items: map[int64]*domain.Group{
			10: {ID: 10, Name: "mydev", Members: []domain.GroupMember{{UID: 1, Role: RoleOwner}}},
		}},
		Projects: &fakeProjectStore{nextID: 30, items: map[int64]*domain.Project{
			20: {ID: 20, Name: "apimind", GroupID: 10, Members: []domain.ProjectMember{{UID: 1, Role: RoleOwner}}},
		}},
		Wikis: fakeWikiStore{items: map[int64]*domain.Wiki{
			20: {ProjectID: 20, UID: 1, Markdown: "# Legacy Wiki", Desc: "<h1>Legacy Wiki</h1>", AddTime: 100, UpTime: 200},
		}},
	})
}

func TestCreateWorkspaceDocUsesProjectZeroAndParentZero(t *testing.T) {
	store := newFakeDocStore()
	svc := testService(store)
	item, code, msg, err := svc.Create(context.Background(), CreateInput{
		Scope: Scope{WorkspaceID: 10, ProjectID: 0},
		Title: "规范",
		Actor: Actor{UID: 1, ScopeRole: RoleOwner},
	})
	if err != nil || code != 0 {
		t.Fatalf("Create() code=%d msg=%q err=%v", code, msg, err)
	}
	if item.ProjectID != 0 || item.ParentID != 0 || item.DocType != DocTypeMarkdown {
		t.Fatalf("unexpected doc item: %#v", item)
	}
}

func TestEnsureWorkspaceProjectCreatesSpecialDocsProject(t *testing.T) {
	store := newFakeDocStore()
	svc := testService(store)
	project, code, msg, err := svc.EnsureWorkspaceProject(context.Background(), 10, Actor{UID: 1, ScopeRole: RoleOwner})
	if err != nil || code != 0 {
		t.Fatalf("EnsureWorkspaceProject() code=%d msg=%q err=%v", code, msg, err)
	}
	if project.ID == 0 || project.GroupID != 10 || project.Kind != ProjectKindWorkspaceDocs || project.Name != WorkspaceDocsProjectName {
		t.Fatalf("unexpected docs project: %#v", project)
	}
	again, code, msg, err := svc.EnsureWorkspaceProject(context.Background(), 10, Actor{UID: 1, ScopeRole: RoleOwner})
	if err != nil || code != 0 {
		t.Fatalf("EnsureWorkspaceProject() again code=%d msg=%q err=%v", code, msg, err)
	}
	if again.ID != project.ID {
		t.Fatalf("expected existing project %d, got %d", project.ID, again.ID)
	}
}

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

func TestManagedDocGroupsRejectManualUpdateMoveAndDelete(t *testing.T) {
	store := newFakeDocStore()
	svc := testService(store)

	project, code, msg, err := svc.EnsureWorkspaceProject(context.Background(), 10, Actor{UID: 1, ScopeRole: RoleOwner})
	if err != nil || code != 0 {
		t.Fatalf("EnsureWorkspaceProject() code=%d msg=%q err=%v", code, msg, err)
	}

	items, _ := store.ListByScope(context.Background(), 10, project.ID)
	var publicGroup, projectGroup domain.Doc
	for _, item := range items {
		if item.Slug == "public" {
			publicGroup = item
		}
		if item.Slug == "project-20" {
			projectGroup = item
		}
	}
	if publicGroup.ID == 0 || projectGroup.ID == 0 {
		t.Fatalf("managed groups not found: %#v", items)
	}

	_, code, msg, err = svc.Update(context.Background(), UpdateInput{
		ID:      publicGroup.ID,
		Title:   "公共文档",
		Slug:    publicGroup.Slug,
		DocType: DocTypeGroup,
		Actor:   Actor{UID: 1, ScopeRole: RoleOwner},
	})
	if err != nil {
		t.Fatalf("Update() err=%v", err)
	}
	if code == 0 || !strings.Contains(msg, "系统文档分组不允许手工修改") {
		t.Fatalf("Update() code=%d msg=%q", code, msg)
	}

	_, code, msg, err = svc.Move(context.Background(), MoveInput{
		ID:       projectGroup.ID,
		ParentID: 999,
		Sort:     2,
		Actor:    Actor{UID: 1, ScopeRole: RoleOwner},
	})
	if err != nil {
		t.Fatalf("Move() err=%v", err)
	}
	if code == 0 || !strings.Contains(msg, "系统文档分组不允许手工移动") {
		t.Fatalf("Move() code=%d msg=%q", code, msg)
	}

	code, msg, err = svc.Delete(context.Background(), DeleteInput{ID: projectGroup.ID, Actor: Actor{UID: 1, ScopeRole: RoleOwner}})
	if err != nil {
		t.Fatalf("Delete() err=%v", err)
	}
	if code == 0 || !strings.Contains(msg, "系统文档分组不允许删除") {
		t.Fatalf("Delete() code=%d msg=%q", code, msg)
	}
}

func TestCustomDocGroupCanBeUpdatedMovedAndDeleted(t *testing.T) {
	store := newFakeDocStore()
	svc := testService(store)
	created, code, msg, err := svc.Create(context.Background(), CreateInput{
		Scope:   Scope{WorkspaceID: 10},
		Title:   "新分组",
		Slug:    "custom",
		DocType: DocTypeGroup,
		Actor:   Actor{UID: 1, ScopeRole: RoleOwner},
	})
	if err != nil || code != 0 {
		t.Fatalf("Create() code=%d msg=%q err=%v", code, msg, err)
	}

	updated, code, msg, err := svc.Update(context.Background(), UpdateInput{
		ID:      created.ID,
		Title:   "自定义分组",
		Slug:    "custom-renamed",
		DocType: DocTypeGroup,
		Actor:   Actor{UID: 1, ScopeRole: RoleOwner},
	})
	if err != nil || code != 0 {
		t.Fatalf("Update() code=%d msg=%q err=%v", code, msg, err)
	}
	if updated.Title != "自定义分组" || updated.Slug != "custom-renamed" {
		t.Fatalf("unexpected updated group: %#v", updated)
	}

	moved, code, msg, err := svc.Move(context.Background(), MoveInput{
		ID:       created.ID,
		ParentID: 99,
		Sort:     3,
		Actor:    Actor{UID: 1, ScopeRole: RoleOwner},
	})
	if err != nil || code != 0 {
		t.Fatalf("Move() code=%d msg=%q err=%v", code, msg, err)
	}
	if moved.ParentID != 99 || moved.Sort != 3 {
		t.Fatalf("unexpected moved group: %#v", moved)
	}

	code, msg, err = svc.Delete(context.Background(), DeleteInput{ID: created.ID, Actor: Actor{UID: 1, ScopeRole: RoleOwner}})
	if err != nil || code != 0 {
		t.Fatalf("Delete() code=%d msg=%q err=%v", code, msg, err)
	}
}

func TestCreateProjectDocRejectsWrongWorkspace(t *testing.T) {
	store := newFakeDocStore()
	svc := testService(store)
	_, code, msg, err := svc.Create(context.Background(), CreateInput{
		Scope: Scope{WorkspaceID: 99, ProjectID: 20},
		Title: "错误项目",
		Actor: Actor{UID: 1, ScopeRole: RoleOwner},
	})
	if err != nil {
		t.Fatalf("Create() unexpected err=%v", err)
	}
	if code == 0 || !strings.Contains(msg, "项目不属于工作区") {
		t.Fatalf("expected scope error, code=%d msg=%q", code, msg)
	}
}

func TestListProjectDocsMigratesLegacyWikiWhenEmpty(t *testing.T) {
	store := newFakeDocStore()
	svc := testService(store)
	items, code, msg, err := svc.List(context.Background(), ListInput{
		Scope: Scope{WorkspaceID: 10, ProjectID: 20},
		Actor: Actor{UID: 1, ScopeRole: RoleOwner},
	})
	if err != nil || code != 0 {
		t.Fatalf("List() code=%d msg=%q err=%v", code, msg, err)
	}
	if len(items) != 1 || items[0].ContentMD != "" || items[0].ParentID != 0 {
		t.Fatalf("legacy wiki not migrated: %#v", items)
	}
	got, code, msg, err := svc.Get(context.Background(), GetInput{ID: items[0].ID, Actor: Actor{UID: 1, ScopeRole: RoleOwner}})
	if err != nil || code != 0 {
		t.Fatalf("Get() code=%d msg=%q err=%v", code, msg, err)
	}
	if got.ContentMD != "# Legacy Wiki" {
		t.Fatalf("legacy wiki content not migrated: %#v", got)
	}
}

func TestUpdateMoveAndDeleteDoc(t *testing.T) {
	store := newFakeDocStore()
	svc := testService(store)
	created, _, _, _ := svc.Create(context.Background(), CreateInput{
		Scope: Scope{WorkspaceID: 10},
		Title: "旧标题",
		Actor: Actor{UID: 1, ScopeRole: RoleOwner},
	})
	updated, code, msg, err := svc.Update(context.Background(), UpdateInput{
		ID: created.ID, Title: "新标题", ContentMD: "## body", Actor: Actor{UID: 1, ScopeRole: RoleOwner},
	})
	if err != nil || code != 0 || updated.Title != "新标题" || updated.ContentMD != "## body" {
		t.Fatalf("Update() code=%d msg=%q item=%#v err=%v", code, msg, updated, err)
	}
	moved, code, msg, err := svc.Move(context.Background(), MoveInput{
		ID: created.ID, ParentID: 99, Sort: 2, Actor: Actor{UID: 1, ScopeRole: RoleOwner},
	})
	if err != nil || code != 0 || moved.ParentID != 99 || moved.Sort != 2 {
		t.Fatalf("Move() code=%d msg=%q item=%#v err=%v", code, msg, moved, err)
	}
	code, msg, err = svc.Delete(context.Background(), DeleteInput{ID: created.ID, Actor: Actor{UID: 1, ScopeRole: RoleOwner}})
	if err != nil || code != 0 {
		t.Fatalf("Delete() code=%d msg=%q err=%v", code, msg, err)
	}
	items, _, _, _ := svc.List(context.Background(), ListInput{Scope: Scope{WorkspaceID: 10}, Actor: Actor{UID: 1, ScopeRole: RoleOwner}})
	if len(items) != 0 {
		t.Fatalf("deleted doc should not be listed: %#v", items)
	}
}
