package project

import (
	"context"
	"strings"
	"time"

	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

type ProjectRepository interface {
	CountByName(ctx context.Context, name string, groupID int64) (int64, error)
	Create(ctx context.Context, project *domain.Project) error
	Get(ctx context.Context, id int64) (*domain.Project, error)
	ListByGroupWithPaging(ctx context.Context, groupID, page, limit int64) ([]domain.Project, error)
	CountByGroup(ctx context.Context, groupID int64) (int64, error)
	SoftDelete(ctx context.Context, id int64) error
	SoftDeleteByGroup(ctx context.Context, groupID int64) error
	Update(ctx context.Context, id int64, updates bson.M) error
}

type CategoryRepository interface {
	Create(ctx context.Context, cat *domain.InterfaceCategory) error
	SoftDeleteByProject(ctx context.Context, projectID int64) error
}

type CollectionRepository interface {
	Create(ctx context.Context, col *domain.InterfaceCollection) error
}

type InterfaceRepository interface {
	SoftDeleteByProject(ctx context.Context, projectID int64) error
}

type Service struct {
	Projects    ProjectRepository
	Categories  CategoryRepository
	Collections CollectionRepository
	Interfaces  InterfaceRepository
}

func (s *Service) Add(ctx context.Context, input AddInput) (*domain.Project, int64, string, error) {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || input.GroupID <= 0 {
		return nil, 400, "项目名称或分组不能为空", nil
	}
	count, err := s.Projects.CountByName(ctx, input.Name, input.GroupID)
	if err != nil {
		return nil, 0, "", err
	}
	if count > 0 {
		return nil, 400, "项目名已存在", nil
	}
	now := time.Now().Unix()
	projectType := input.ProjectType
	if projectType == "" {
		projectType = "private"
	}
	basePath := input.BasePath
	if basePath == "/" {
		basePath = ""
	}
	project := &domain.Project{
		Name:              input.Name,
		BasePath:          basePath,
		Desc:              input.Desc,
		GroupID:           input.GroupID,
		ProjectType:       projectType,
		Members:           []domain.ProjectMember{},
		Env:               []domain.ProjectEnv{{Name: "local", Domain: "http://127.0.0.1"}},
		Icon:              input.Icon,
		Color:             input.Color,
		AddTime:           now,
		UpTime:            now,
		PreScript:         "",
		AfterScript:       "",
		ProjectMockScript: "",
		Tag:               []domain.ProjectTag{},
	}
	if err := s.Projects.Create(ctx, project); err != nil {
		return nil, 0, "", err
	}
	if s.Collections != nil {
		col := &domain.InterfaceCollection{
			Name:      "公共测试集",
			ProjectID: project.ID,
			Desc:      "公共测试集",
			AddTime:   now,
			UpTime:    now,
			Index:     0,
		}
		if err := s.Collections.Create(ctx, col); err != nil {
			return nil, 0, "", err
		}
	}
	if s.Categories != nil {
		cat := &domain.InterfaceCategory{
			Name:      "公共分类",
			ProjectID: project.ID,
			Desc:      "公共分类",
			AddTime:   now,
			UpTime:    now,
			Index:     0,
		}
		if err := s.Categories.Create(ctx, cat); err != nil {
			return nil, 0, "", err
		}
	}
	return project, 0, "成功！", nil
}

func (s *Service) Get(ctx context.Context, id int64) (*domain.Project, int64, string, error) {
	if id <= 0 {
		return nil, 400, "项目不存在", nil
	}
	project, err := s.Projects.Get(ctx, id)
	if err != nil {
		return nil, 0, "", err
	}
	if project == nil {
		return nil, 404, "项目不存在", nil
	}
	return project, 0, "成功！", nil
}

func (s *Service) List(ctx context.Context, groupID, page, limit int64) ([]domain.Project, int64, error) {
	projects, err := s.Projects.ListByGroupWithPaging(ctx, groupID, page, limit)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.Projects.CountByGroup(ctx, groupID)
	if err != nil {
		return nil, 0, err
	}
	return projects, total, nil
}

func (s *Service) Update(ctx context.Context, input UpdateInput) (int64, string, error) {
	if input.ID <= 0 {
		return 400, "项目不存在", nil
	}
	updates := bson.M{}
	if strings.TrimSpace(input.Name) != "" {
		updates["name"] = strings.TrimSpace(input.Name)
	}
	if input.ProjectType != "" {
		updates["project_type"] = input.ProjectType
	}
	if input.BasePath != "" {
		updates["basepath"] = input.BasePath
	}
	if input.Desc != "" {
		updates["desc"] = input.Desc
	}
	if input.GroupID > 0 {
		updates["group_id"] = input.GroupID
	}
	updates["switch_notice"] = input.SwitchNotice
	updates["strice"] = input.Strict
	updates["is_json5"] = input.IsJSON5
	if len(input.Tag) > 0 {
		updates["tag"] = input.Tag
	}
	if err := s.Projects.Update(ctx, input.ID, updates); err != nil {
		return 0, "", err
	}
	return 0, "成功！", nil
}

func (s *Service) Delete(ctx context.Context, id int64) (int64, string, error) {
	if id <= 0 {
		return 400, "项目不存在", nil
	}
	if s.Interfaces != nil {
		if err := s.Interfaces.SoftDeleteByProject(ctx, id); err != nil {
			return 0, "", err
		}
	}
	if s.Categories != nil {
		if err := s.Categories.SoftDeleteByProject(ctx, id); err != nil {
			return 0, "", err
		}
	}
	if err := s.Projects.SoftDelete(ctx, id); err != nil {
		return 0, "", err
	}
	return 0, "成功！", nil
}

type AddInput struct {
	Name        string
	BasePath    string
	Desc        string
	GroupID     int64
	ProjectType string
	Icon        string
	Color       string
}

type UpdateInput struct {
	ID           int64
	Name         string
	ProjectType  string
	BasePath     string
	SwitchNotice bool
	Desc         string
	GroupID      int64
	Strict       bool
	IsJSON5      bool
	Tag          []domain.ProjectTag
}
