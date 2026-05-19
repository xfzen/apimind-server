package iface

import (
	"context"
	"strings"
	"time"

	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

type InterfaceRepository interface {
	Create(ctx context.Context, iface *domain.Interface) error
	Get(ctx context.Context, id int64) (*domain.Interface, error)
	ListByProjectWithPage(ctx context.Context, projectID, page, limit int64) ([]domain.Interface, error)
	ListByCategoryWithPage(ctx context.Context, catID, page, limit int64) ([]domain.Interface, error)
	ListByCategory(ctx context.Context, catID int64, projection bson.M) ([]domain.Interface, error)
	CountByProject(ctx context.Context, projectID int64) (int64, error)
	Count(ctx context.Context, filter bson.M) (int64, error)
	SoftDelete(ctx context.Context, id int64) error
	SoftDeleteByCategory(ctx context.Context, catID int64) error
	Update(ctx context.Context, id int64, updateFields bson.M) error
}

type CategoryRepository interface {
	Create(ctx context.Context, cat *domain.InterfaceCategory) error
	Get(ctx context.Context, id int64) (*domain.InterfaceCategory, error)
	ListByProject(ctx context.Context, projectID int64) ([]domain.InterfaceCategory, error)
	Update(ctx context.Context, id int64, updates bson.M) error
	SoftDelete(ctx context.Context, id int64) error
}

type Service struct {
	Interfaces InterfaceRepository
	Categories CategoryRepository
}

func (s *Service) Add(ctx context.Context, input AddInput) (*domain.Interface, int64, string, error) {
	if strings.TrimSpace(input.Title) == "" || strings.TrimSpace(input.Path) == "" || input.ProjectID <= 0 {
		return nil, 400, "接口名称、路径或项目不能为空", nil
	}
	method := strings.ToUpper(strings.TrimSpace(input.Method))
	if method == "" {
		method = "GET"
	}
	now := time.Now().Unix()
	iface := &domain.Interface{
		Title:        strings.TrimSpace(input.Title),
		Path:         strings.TrimSpace(input.Path),
		Method:       method,
		ProjectID:    input.ProjectID,
		CatID:        input.CatID,
		Desc:         input.Desc,
		AddTime:      now,
		UpTime:       now,
		Status:       "undone",
		Type:         "static",
		QueryPath:    domain.InterfaceQueryPath{Path: strings.TrimSpace(input.Path), Params: []domain.InterfaceQueryParam{}},
		ReqBodyType:  "json",
		ReqBodyOther: input.ReqBody,
		ResBodyType:  "json",
		ResBody:      input.ResBody,
	}
	if err := s.Interfaces.Create(ctx, iface); err != nil {
		return nil, 0, "", err
	}
	return iface, 0, "成功！", nil
}

func (s *Service) Get(ctx context.Context, id int64) (*domain.Interface, int64, string, error) {
	if id <= 0 {
		return nil, 400, "接口不存在", nil
	}
	iface, err := s.Interfaces.Get(ctx, id)
	if err != nil {
		return nil, 0, "", err
	}
	if iface == nil {
		return nil, 404, "接口不存在", nil
	}
	return iface, 0, "成功！", nil
}

func (s *Service) List(ctx context.Context, projectID, page, limit int64) ([]domain.Interface, int64, error) {
	list, err := s.Interfaces.ListByProjectWithPage(ctx, projectID, page, limit)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.Interfaces.CountByProject(ctx, projectID)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *Service) ListByCategory(ctx context.Context, catID, page, limit int64) ([]domain.Interface, int64, error) {
	list, err := s.Interfaces.ListByCategoryWithPage(ctx, catID, page, limit)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.Interfaces.Count(ctx, bson.M{"catid": catID})
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *Service) Update(ctx context.Context, input UpdateInput) (int64, string, error) {
	if input.ID <= 0 {
		return 400, "接口不存在", nil
	}
	updates := bson.M{}
	if strings.TrimSpace(input.Title) != "" {
		updates["title"] = strings.TrimSpace(input.Title)
	}
	if strings.TrimSpace(input.Path) != "" {
		path := strings.TrimSpace(input.Path)
		updates["path"] = path
		updates["query_path"] = domain.InterfaceQueryPath{Path: path, Params: []domain.InterfaceQueryParam{}}
	}
	if input.Method != "" {
		updates["method"] = strings.ToUpper(strings.TrimSpace(input.Method))
	}
	if input.CatID > 0 {
		updates["catid"] = input.CatID
	}
	if input.Desc != "" {
		updates["desc"] = input.Desc
	}
	if input.ReqBody != "" {
		updates["req_body_other"] = input.ReqBody
	}
	if input.ResBody != "" {
		updates["res_body"] = input.ResBody
	}
	if err := s.Interfaces.Update(ctx, input.ID, updates); err != nil {
		return 0, "", err
	}
	return 0, "成功！", nil
}

func (s *Service) Delete(ctx context.Context, id int64) (int64, string, error) {
	if id <= 0 {
		return 400, "接口不存在", nil
	}
	if err := s.Interfaces.SoftDelete(ctx, id); err != nil {
		return 0, "", err
	}
	return 0, "成功！", nil
}

func (s *Service) AddCategory(ctx context.Context, projectID int64, name, desc string) (*domain.InterfaceCategory, int64, string, error) {
	name = strings.TrimSpace(name)
	if projectID <= 0 || name == "" {
		return nil, 400, "分类名称或项目不能为空", nil
	}
	now := time.Now().Unix()
	cat := &domain.InterfaceCategory{Name: name, ProjectID: projectID, Desc: desc, AddTime: now, UpTime: now}
	if err := s.Categories.Create(ctx, cat); err != nil {
		return nil, 0, "", err
	}
	return cat, 0, "成功！", nil
}

func (s *Service) ListMenu(ctx context.Context, projectID int64) ([]MenuCategory, error) {
	cats, err := s.Categories.ListByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	menu := make([]MenuCategory, 0, len(cats))
	for _, cat := range cats {
		items, err := s.Interfaces.ListByCategory(ctx, cat.ID, nil)
		if err != nil {
			return nil, err
		}
		menu = append(menu, MenuCategory{Category: cat, Interfaces: items})
	}
	return menu, nil
}

func (s *Service) UpdateCategory(ctx context.Context, id int64, name, desc string) (int64, string, error) {
	if id <= 0 {
		return 400, "分类不存在", nil
	}
	updates := bson.M{}
	if strings.TrimSpace(name) != "" {
		updates["name"] = strings.TrimSpace(name)
	}
	if desc != "" {
		updates["desc"] = desc
	}
	if err := s.Categories.Update(ctx, id, updates); err != nil {
		return 0, "", err
	}
	return 0, "成功！", nil
}

func (s *Service) DeleteCategory(ctx context.Context, id int64) (int64, string, error) {
	if id <= 0 {
		return 400, "分类不存在", nil
	}
	if err := s.Interfaces.SoftDeleteByCategory(ctx, id); err != nil {
		return 0, "", err
	}
	if err := s.Categories.SoftDelete(ctx, id); err != nil {
		return 0, "", err
	}
	return 0, "成功！", nil
}

type AddInput struct {
	ProjectID int64
	Title     string
	Path      string
	Method    string
	CatID     int64
	Desc      string
	ReqBody   string
	ResBody   string
}

type UpdateInput struct {
	ID      int64
	Title   string
	Path    string
	Method  string
	CatID   int64
	Desc    string
	ReqBody string
	ResBody string
}

type MenuCategory struct {
	Category   domain.InterfaceCategory
	Interfaces []domain.Interface
}
