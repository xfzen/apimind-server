package apimind

import (
	"context"
	"testing"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/domain"
	docsvc "apimind/internal/service/doc"
	groupsvc "apimind/internal/service/group"

	"go.mongodb.org/mongo-driver/bson"
)

type fakeGroupRepo struct {
	created *domain.Group
	updates bson.M
	items   []domain.Group
	private *domain.Group
}

func (r *fakeGroupRepo) CountByName(ctx context.Context, name string) (int64, error) {
	return 0, nil
}

func (r *fakeGroupRepo) Create(ctx context.Context, group *domain.Group) error {
	if group.ID == 0 {
		group.ID = 71
	}
	r.created = group
	return nil
}

func (r *fakeGroupRepo) Get(ctx context.Context, id int64) (*domain.Group, error) {
	if r.created != nil && r.created.ID == id {
		return r.created, nil
	}
	if r.private != nil && r.private.ID == id {
		return r.private, nil
	}
	return nil, nil
}

func (r *fakeGroupRepo) GetPrivateByUID(ctx context.Context, uid int64) (*domain.Group, error) {
	return r.private, nil
}

func (r *fakeGroupRepo) ListPublic(ctx context.Context) ([]domain.Group, error) {
	return r.items, nil
}

func (r *fakeGroupRepo) SoftDelete(ctx context.Context, id int64) error {
	return nil
}

func (r *fakeGroupRepo) Update(ctx context.Context, id int64, updates bson.M) error {
	r.updates = updates
	return nil
}

type fakeWorkspaceDocsProjectRepo struct {
	items []domain.Project
}

func (r *fakeWorkspaceDocsProjectRepo) Get(_ context.Context, id int64) (*domain.Project, error) {
	for index := range r.items {
		if r.items[index].ID == id {
			return &r.items[index], nil
		}
	}
	return nil, nil
}

func (r *fakeWorkspaceDocsProjectRepo) FindByGroupAndKind(_ context.Context, groupID int64, kind string) (*domain.Project, error) {
	for index := range r.items {
		if r.items[index].GroupID == groupID && r.items[index].Kind == kind {
			return &r.items[index], nil
		}
	}
	return nil, nil
}

func (r *fakeWorkspaceDocsProjectRepo) ListByGroup(_ context.Context, groupID int64) ([]domain.Project, error) {
	items := make([]domain.Project, 0, len(r.items))
	for _, item := range r.items {
		if item.GroupID == groupID {
			items = append(items, item)
		}
	}
	return items, nil
}

func (r *fakeWorkspaceDocsProjectRepo) Create(_ context.Context, project *domain.Project) error {
	project.ID = int64(90 + len(r.items) + 1)
	r.items = append(r.items, *project)
	return nil
}

type fakeWorkspaceDocsStore struct {
	items []domain.Doc
}

func (s *fakeWorkspaceDocsStore) ListByScope(_ context.Context, workspaceID, projectID int64) ([]domain.Doc, error) {
	items := make([]domain.Doc, 0, len(s.items))
	for _, item := range s.items {
		if item.WorkspaceID == workspaceID && item.ProjectID == projectID {
			items = append(items, item)
		}
	}
	return items, nil
}

func (s *fakeWorkspaceDocsStore) Get(_ context.Context, id int64) (*domain.Doc, error) {
	for index := range s.items {
		if s.items[index].ID == id {
			return &s.items[index], nil
		}
	}
	return nil, nil
}

func (s *fakeWorkspaceDocsStore) FirstByScope(ctx context.Context, workspaceID, projectID int64) (*domain.Doc, error) {
	items, err := s.ListByScope(ctx, workspaceID, projectID)
	if err != nil || len(items) == 0 {
		return nil, err
	}
	return &items[0], nil
}

func (s *fakeWorkspaceDocsStore) Create(_ context.Context, doc *domain.Doc) error {
	doc.ID = int64(len(s.items) + 1)
	s.items = append(s.items, *doc)
	return nil
}

func (s *fakeWorkspaceDocsStore) Update(_ context.Context, _ int64, _ bson.M) error {
	return nil
}

func (s *fakeWorkspaceDocsStore) SoftDelete(_ context.Context, _, _ int64) error {
	return nil
}

func TestAddGroupCreatesWorkspaceDocsProjectForCreator(t *testing.T) {
	groups := &fakeGroupRepo{}
	projects := &fakeWorkspaceDocsProjectRepo{}
	docs := &fakeWorkspaceDocsStore{}
	logic := NewAddGroupLogic(context.Background(), &svc.ServiceContext{
		GroupService: &groupsvc.Service{Groups: groups},
		DocService: docsvc.NewService(docsvc.Deps{
			Groups:   groups,
			Projects: projects,
			Docs:     docs,
		}),
	})

	resp, err := logic.AddGroup(&types.GroupAddReq{
		GroupNameLegacy: "新工作区",
		GroupDescLegacy: "workspace with default docs",
	}, docsvc.Actor{UID: 7, Username: "creator"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Errcode != 0 {
		t.Fatalf("errcode=%d errmsg=%q", resp.Errcode, resp.Errmsg)
	}
	if groups.created == nil || groups.created.UID != 7 {
		t.Fatalf("workspace owner=%#v, want uid 7", groups.created)
	}
	if len(projects.items) != 1 {
		t.Fatalf("created projects=%d, want 1", len(projects.items))
	}
	project := projects.items[0]
	if project.Name != docsvc.WorkspaceDocsProjectName || project.Kind != docsvc.ProjectKindWorkspaceDocs || project.GroupID != groups.created.ID {
		t.Fatalf("unexpected workspace docs project: %#v", project)
	}
	if len(docs.items) != 2 || docs.items[0].Title != docsvc.DocGroupPublicTitle || docs.items[1].Title != docsvc.DocGroupTemplatesTitle {
		t.Fatalf("default docs groups=%#v", docs.items)
	}
}

func TestAddGroupAcceptsYApiWebUISnakeCaseFields(t *testing.T) {
	repo := &fakeGroupRepo{}
	projects := &fakeWorkspaceDocsProjectRepo{}
	docs := &fakeWorkspaceDocsStore{}
	logic := NewAddGroupLogic(context.Background(), &svc.ServiceContext{
		GroupService: &groupsvc.Service{Groups: repo},
		DocService: docsvc.NewService(docsvc.Deps{
			Groups:   repo,
			Projects: projects,
			Docs:     docs,
		}),
	})

	resp, err := logic.AddGroup(&types.GroupAddReq{
		GroupNameLegacy: "手工-工作区",
		GroupDescLegacy: "manual workspace",
	}, docsvc.Actor{UID: 7, Username: "creator", UserRole: docsvc.RoleAdmin})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Errcode != 0 {
		t.Fatalf("errcode=%d errmsg=%q", resp.Errcode, resp.Errmsg)
	}
	if repo.created == nil {
		t.Fatal("group was not created")
	}
	if repo.created.Name != "手工-工作区" {
		t.Fatalf("group name=%q", repo.created.Name)
	}
	if repo.created.Description != "manual workspace" {
		t.Fatalf("group desc=%q", repo.created.Description)
	}
}

func TestUpdateGroupAcceptsYApiWebUISnakeCaseFields(t *testing.T) {
	repo := &fakeGroupRepo{}
	logic := NewUpdateGroupLogic(context.Background(), &svc.ServiceContext{
		GroupService: &groupsvc.Service{Groups: repo},
	})

	resp, err := logic.UpdateGroup(&types.GroupChangeReq{
		Id:        11,
		GroupName: "手工-工作区",
		GroupDesc: "manual workspace",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Errcode != 0 {
		t.Fatalf("errcode=%d errmsg=%q", resp.Errcode, resp.Errmsg)
	}
	if got := repo.updates["group_name"]; got != "手工-工作区" {
		t.Fatalf("group_name update=%#v", got)
	}
	if got := repo.updates["group_desc"]; got != "manual workspace" {
		t.Fatalf("group_desc update=%#v", got)
	}
}

func TestListGroupsIncludesSystemWorkspaceForOriginalWorkspaceUI(t *testing.T) {
	repo := &fakeGroupRepo{
		private: &domain.Group{ID: 1, Name: "User-7", Type: "private"},
		items: []domain.Group{
			{ID: 2, Name: "mydev", Type: "public"},
			{ID: 3, Name: "_system", Type: "system", Hidden: true},
		},
	}
	projects := &fakeWorkspaceDocsProjectRepo{}
	docs := &fakeWorkspaceDocsStore{}
	logic := NewListGroupsLogic(context.Background(), &svc.ServiceContext{
		GroupService: &groupsvc.Service{Groups: repo},
		DocService: docsvc.NewService(docsvc.Deps{
			Groups:   repo,
			Projects: projects,
			Docs:     docs,
		}),
	})

	resp, err := logic.ListGroups(&types.Empty{}, 7)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Errcode != 0 {
		t.Fatalf("errcode=%d errmsg=%q", resp.Errcode, resp.Errmsg)
	}
	if len(resp.Data) != 3 {
		t.Fatalf("group count=%d, want 3: %+v", len(resp.Data), resp.Data)
	}
	system := resp.Data[2]
	if system.GroupName != "_system" || system.Typ != "system" {
		t.Fatalf("system workspace not exposed correctly: %+v", system)
	}
	if !system.Hidden {
		t.Fatalf("system workspace hidden flag not exposed: %+v", system)
	}
	if len(projects.items) != 1 || projects.items[0].GroupID != repo.private.ID || projects.items[0].Kind != docsvc.ProjectKindWorkspaceDocs {
		t.Fatalf("private workspace docs project=%#v", projects.items)
	}
}
