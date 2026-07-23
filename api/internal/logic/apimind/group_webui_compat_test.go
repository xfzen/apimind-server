package apimind

import (
	"context"
	"testing"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/domain"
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
	r.created = group
	return nil
}

func (r *fakeGroupRepo) Get(ctx context.Context, id int64) (*domain.Group, error) {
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

func TestAddGroupAcceptsYApiWebUISnakeCaseFields(t *testing.T) {
	repo := &fakeGroupRepo{}
	logic := NewAddGroupLogic(context.Background(), &svc.ServiceContext{
		GroupService: &groupsvc.Service{Groups: repo},
	})

	resp, err := logic.AddGroup(&types.GroupAddReq{
		GroupNameLegacy: "手工-工作区",
		GroupDescLegacy: "manual workspace",
	})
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
	logic := NewListGroupsLogic(context.Background(), &svc.ServiceContext{
		GroupService: &groupsvc.Service{Groups: repo},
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
}
