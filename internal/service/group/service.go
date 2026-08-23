package group

import (
	"context"
	"strconv"
	"strings"
	"time"

	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

type Repository interface {
	CountByName(ctx context.Context, name string) (int64, error)
	Create(ctx context.Context, group *domain.Group) error
	Get(ctx context.Context, id int64) (*domain.Group, error)
	GetPrivateByUID(ctx context.Context, uid int64) (*domain.Group, error)
	ListPublic(ctx context.Context) ([]domain.Group, error)
	SoftDelete(ctx context.Context, id int64) error
	Update(ctx context.Context, id int64, updates bson.M) error
}

type Service struct {
	Groups Repository
}

func (s *Service) Add(ctx context.Context, name, desc string, ownerUID int64) (*domain.Group, int64, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, 400, "分组名不能为空", nil
	}
	count, err := s.Groups.CountByName(ctx, name)
	if err != nil {
		return nil, 0, "", err
	}
	if count > 0 {
		return nil, 400, "分组名已存在", nil
	}
	now := time.Now().Unix()
	group := &domain.Group{
		UID:         ownerUID,
		Name:        name,
		Description: desc,
		AddTime:     now,
		UpTime:      now,
		Type:        "public",
		Members:     []domain.GroupMember{},
	}
	if err := s.Groups.Create(ctx, group); err != nil {
		return nil, 0, "", err
	}
	return group, 0, "成功！", nil
}

func (s *Service) Get(ctx context.Context, id int64) (*domain.Group, int64, string, error) {
	if id <= 0 {
		return nil, 400, "分组不存在", nil
	}
	group, err := s.Groups.Get(ctx, id)
	if err != nil {
		return nil, 0, "", err
	}
	if group == nil {
		return nil, 404, "分组不存在", nil
	}
	return group, 0, "成功！", nil
}

func (s *Service) EnsurePrivateGroup(ctx context.Context, uid int64) (*domain.Group, int64, string, error) {
	if uid <= 0 {
		return nil, 40011, "请登录...", nil
	}
	group, err := s.Groups.GetPrivateByUID(ctx, uid)
	if err != nil {
		return nil, 0, "", err
	}
	if group != nil {
		return group, 0, "成功！", nil
	}

	now := time.Now().Unix()
	group = &domain.Group{
		UID:         uid,
		Name:        "User-" + strconv.FormatInt(uid, 10),
		Description: "",
		AddTime:     now,
		UpTime:      now,
		Type:        "private",
		Members:     []domain.GroupMember{},
		CustomField: domain.GroupCustomField{},
	}
	if err := s.Groups.Create(ctx, group); err != nil {
		return nil, 0, "", err
	}
	return group, 0, "成功！", nil
}

func (s *Service) List(ctx context.Context) ([]domain.Group, error) {
	return s.Groups.ListPublic(ctx)
}

func (s *Service) Update(ctx context.Context, id int64, name, desc string) (int64, string, error) {
	if id <= 0 {
		return 400, "分组不存在", nil
	}
	updates := bson.M{"up_time": time.Now().Unix()}
	if strings.TrimSpace(name) != "" {
		updates["group_name"] = strings.TrimSpace(name)
	}
	if desc != "" {
		updates["group_desc"] = desc
	}
	if err := s.Groups.Update(ctx, id, updates); err != nil {
		return 0, "", err
	}
	return 0, "成功！", nil
}

func (s *Service) Delete(ctx context.Context, id int64) (int64, string, error) {
	if id <= 0 {
		return 400, "分组不存在", nil
	}
	if err := s.Groups.SoftDelete(ctx, id); err != nil {
		return 0, "", err
	}
	return 0, "成功！", nil
}
