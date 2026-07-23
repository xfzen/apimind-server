package template

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/bson"

	"apimind/internal/domain"
)

type Deps struct {
	Groups     GroupStore
	Projects   ProjectStore
	Categories CategoryStore
	Interfaces InterfaceStore
	Users      UserStore
}

type Service struct {
	deps Deps
}

func NewService(deps Deps) *Service {
	return &Service{deps: deps}
}

func (s *Service) ListProjects(ctx context.Context, _ ListProjectsInput) ([]TemplateProject, error) {
	workspace, project, err := s.systemTemplateProject(ctx)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return []TemplateProject{}, nil
	}
	return []TemplateProject{{
		ID:          project.ID,
		Name:        project.Name,
		Workspace:   workspace.Name,
		WorkspaceID: workspace.ID,
		Kind:        projectKind(project.Kind),
		ProjectType: project.ProjectType,
		Source:      "system",
	}}, nil
}

func (s *Service) List(ctx context.Context, in ListInput) ([]TemplateDocument, error) {
	return s.list(ctx, in)
}

func (s *Service) Search(ctx context.Context, in ListInput) ([]TemplateDocument, error) {
	return s.list(ctx, in)
}

func (s *Service) Get(ctx context.Context, in GetInput) (TemplateDocument, error) {
	key := strings.TrimSpace(in.Key)
	if key == "" {
		return TemplateDocument{}, errors.New("template key is required")
	}
	_, project, err := s.systemTemplateProject(ctx)
	if err != nil {
		return TemplateDocument{}, err
	}
	if project == nil {
		return TemplateDocument{}, fmt.Errorf("template project %s/%s not found", SystemWorkspaceName, SystemTemplatesName)
	}
	iface, err := s.deps.Interfaces.FindByTemplateKey(ctx, project.ID, key)
	if err != nil {
		return TemplateDocument{}, err
	}
	if iface == nil {
		return TemplateDocument{}, fmt.Errorf("template %q not found", key)
	}
	doc, err := s.templateDocument(ctx, *iface)
	if err != nil {
		return TemplateDocument{}, err
	}
	return doc, nil
}

func (s *Service) Update(ctx context.Context, in UpdateInput) (TemplateDocument, error) {
	if err := s.ensureAdmin(ctx, in.ActorUID); err != nil {
		return TemplateDocument{}, err
	}
	if err := validateTemplateUpdate(in); err != nil {
		return TemplateDocument{}, err
	}
	_, project, err := s.systemTemplateProject(ctx)
	if err != nil {
		return TemplateDocument{}, err
	}
	if project == nil {
		return TemplateDocument{}, fmt.Errorf("template project %s/%s not found", SystemWorkspaceName, SystemTemplatesName)
	}
	key := strings.TrimSpace(in.Key)
	iface, err := s.deps.Interfaces.FindByTemplateKey(ctx, project.ID, key)
	if err != nil {
		return TemplateDocument{}, err
	}
	if iface == nil {
		return TemplateDocument{}, fmt.Errorf("template %q not found", key)
	}

	updateFields := bson.M{
		"markdown":            in.Markdown,
		"edit_uid":            in.ActorUID,
		"last_change_reason":  strings.TrimSpace(in.ChangeReason),
		"last_change_summary": strings.TrimSpace(in.ChangeSummary),
		"last_changed_by":     in.ActorUID,
		"source":              "web",
	}
	if title := strings.TrimSpace(in.Title); title != "" {
		updateFields["title"] = title
	}
	if desc := strings.TrimSpace(in.Description); desc != "" {
		updateFields["desc"] = desc
	}
	if err := s.deps.Interfaces.Update(ctx, iface.ID, updateFields); err != nil {
		return TemplateDocument{}, err
	}
	return s.Get(ctx, GetInput{Key: key})
}

func (s *Service) list(ctx context.Context, in ListInput) ([]TemplateDocument, error) {
	_, project, err := s.systemTemplateProject(ctx)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return []TemplateDocument{}, nil
	}
	templates, err := s.deps.Interfaces.ListTemplates(ctx, project.ID, strings.TrimSpace(in.AssetType), strings.TrimSpace(in.Keyword), in.Limit)
	if err != nil {
		return nil, err
	}
	catFilter := strings.TrimSpace(in.Category)
	docs := make([]TemplateDocument, 0, len(templates))
	for _, iface := range templates {
		doc, err := s.templateDocument(ctx, iface)
		if err != nil {
			return nil, err
		}
		if catFilter != "" && !strings.EqualFold(doc.Category, catFilter) {
			continue
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

func (s *Service) systemTemplateProject(ctx context.Context) (*domain.Group, *domain.Project, error) {
	if s.deps.Groups == nil || s.deps.Projects == nil {
		return nil, nil, errors.New("template service stores are not configured")
	}
	workspace, err := s.deps.Groups.FindByName(ctx, SystemWorkspaceName)
	if err != nil {
		return nil, nil, err
	}
	if workspace == nil {
		return nil, nil, nil
	}
	project, err := s.deps.Projects.FindByGroupAndName(ctx, workspace.ID, SystemTemplatesName)
	if err != nil {
		return nil, nil, err
	}
	if project == nil {
		return workspace, nil, nil
	}
	if projectKind(project.Kind) != ProjectKindTemplate {
		return nil, nil, fmt.Errorf("project %s/%s is not a template project", SystemWorkspaceName, SystemTemplatesName)
	}
	return workspace, project, nil
}

func (s *Service) templateDocument(ctx context.Context, iface domain.Interface) (TemplateDocument, error) {
	doc := TemplateDocument{
		ID:          iface.ID,
		Key:         iface.TemplateKey,
		Title:       iface.Title,
		CategoryID:  iface.CatID,
		AssetType:   iface.AssetType,
		Description: iface.Desc,
		Markdown:    iface.Markdown,
		Source:      templateSource(iface.Source),
		UpdatedAt:   iface.UpTime,
	}
	if s.deps.Categories != nil && iface.CatID > 0 {
		cat, err := s.deps.Categories.Get(ctx, iface.CatID)
		if err != nil {
			return TemplateDocument{}, err
		}
		if cat != nil {
			doc.Category = cat.Name
		}
	}
	return doc, nil
}

func (s *Service) ensureAdmin(ctx context.Context, uid int64) error {
	if s.deps.Users == nil {
		return errors.New("template service user store is not configured")
	}
	user, err := s.deps.Users.FindByID(ctx, uid)
	if err != nil {
		return err
	}
	if user == nil || strings.TrimSpace(user.Role) != "admin" {
		return errors.New("admin user is required to update system templates")
	}
	return nil
}

func validateTemplateUpdate(in UpdateInput) error {
	if strings.TrimSpace(in.Key) == "" {
		return errors.New("template key is required")
	}
	if strings.TrimSpace(in.Markdown) == "" {
		return errors.New("template markdown is required")
	}
	if strings.TrimSpace(in.ChangeReason) == "" || strings.TrimSpace(in.ChangeSummary) == "" {
		return errors.New("change_reason and change_summary are required")
	}
	if len(in.ForbiddenFields) > 0 {
		return errors.New("template document update must not include HTTP interface fields")
	}
	return nil
}

func projectKind(kind string) string {
	kind = strings.TrimSpace(kind)
	if kind == "" {
		return "api"
	}
	return kind
}

func templateSource(source string) string {
	source = strings.TrimSpace(source)
	if source == "" {
		return "system"
	}
	return source
}
