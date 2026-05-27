package doc

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

type Service struct {
	deps Deps
}

func NewService(deps Deps) *Service {
	return &Service{deps: deps}
}

func (s *Service) EnsureWorkspaceProject(ctx context.Context, workspaceID int64, actor Actor) (*domain.Project, int64, string, error) {
	if workspaceID <= 0 {
		return nil, 400, "工作区id不能为空", nil
	}
	if s.deps.Groups != nil {
		group, err := s.deps.Groups.Get(ctx, workspaceID)
		if err != nil || group == nil {
			if err != nil {
				return nil, 0, "", err
			}
			return nil, 404, "工作区不存在", nil
		}
	}
	scopeActor, err := s.actorForScope(ctx, Scope{WorkspaceID: workspaceID}, actor)
	if err != nil {
		return nil, 0, "", err
	}
	if code, msg := s.canWrite(scopeActor); code != 0 {
		return nil, code, msg, nil
	}
	if s.deps.Projects == nil {
		return nil, 500, "项目存储未初始化", nil
	}
	project, err := s.deps.Projects.FindByGroupAndKind(ctx, workspaceID, ProjectKindWorkspaceDocs)
	if err != nil {
		return nil, 0, "", err
	}
	if project != nil {
		return project, 0, "成功！", nil
	}
	now := time.Now().Unix()
	project = &domain.Project{
		UID:         scopeActor.UID,
		Name:        WorkspaceDocsProjectName,
		BasePath:    "",
		Desc:        "当前工作区的文档项目",
		GroupID:     workspaceID,
		ProjectType: "private",
		Kind:        ProjectKindWorkspaceDocs,
		Members:     []domain.ProjectMember{},
		Env: []domain.ProjectEnv{{
			Name:   "local",
			Domain: "http://127.0.0.1",
		}},
		AddTime: now,
		UpTime:  now,
		Tag:     []domain.ProjectTag{},
	}
	if err := s.deps.Projects.Create(ctx, project); err != nil {
		return nil, 0, "", err
	}
	return project, 0, "成功！", nil
}

func (s *Service) List(ctx context.Context, in ListInput) ([]DocItem, int64, string, error) {
	if code, msg, err := s.validateScope(ctx, in.Scope); code != 0 || err != nil {
		return nil, code, msg, err
	}
	actor, err := s.actorForScope(ctx, in.Scope, in.Actor)
	if err != nil {
		return nil, 0, "", err
	}
	if code, msg := s.canRead(actor); code != 0 {
		return nil, code, msg, nil
	}
	if in.Scope.ProjectID > 0 {
		if err := s.migrateLegacyWiki(ctx, in.Scope, actor); err != nil {
			return nil, 0, "", err
		}
	}
	items, err := s.deps.Docs.ListByScope(ctx, in.Scope.WorkspaceID, in.Scope.ProjectID)
	if err != nil {
		return nil, 0, "", err
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].ParentID == items[j].ParentID {
			return items[i].Sort < items[j].Sort
		}
		return items[i].ParentID < items[j].ParentID
	})
	return mapDocs(items, false), 0, "成功！", nil
}

func (s *Service) Get(ctx context.Context, in GetInput) (DocItem, int64, string, error) {
	item, err := s.deps.Docs.Get(ctx, in.ID)
	if err != nil {
		return DocItem{}, 0, "", err
	}
	if item == nil {
		return DocItem{}, 404, "文档不存在", nil
	}
	if code, msg, err := s.validateScope(ctx, Scope{WorkspaceID: item.WorkspaceID, ProjectID: item.ProjectID}); code != 0 || err != nil {
		return DocItem{}, code, msg, err
	}
	actor, err := s.actorForScope(ctx, Scope{WorkspaceID: item.WorkspaceID, ProjectID: item.ProjectID}, in.Actor)
	if err != nil {
		return DocItem{}, 0, "", err
	}
	if code, msg := s.canRead(actor); code != 0 {
		return DocItem{}, code, msg, nil
	}
	return mapDoc(*item, true), 0, "成功！", nil
}

func (s *Service) Create(ctx context.Context, in CreateInput) (DocItem, int64, string, error) {
	if code, msg, err := s.validateScope(ctx, in.Scope); code != 0 || err != nil {
		return DocItem{}, code, msg, err
	}
	actor, err := s.actorForScope(ctx, in.Scope, in.Actor)
	if err != nil {
		return DocItem{}, 0, "", err
	}
	if code, msg := s.canWrite(actor); code != 0 {
		return DocItem{}, code, msg, nil
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return DocItem{}, 400, "文档标题不能为空", nil
	}
	now := time.Now().Unix()
	docType := strings.TrimSpace(in.DocType)
	if docType == "" {
		docType = DocTypeMarkdown
	}
	item := &domain.Doc{
		WorkspaceID: in.Scope.WorkspaceID,
		ProjectID:   in.Scope.ProjectID,
		ParentID:    in.ParentID,
		Title:       title,
		Slug:        strings.TrimSpace(in.Slug),
		ContentMD:   in.ContentMD,
		DocType:     docType,
		Tags:        in.Tags,
		Sort:        in.Sort,
		CreatedBy:   actor.UID,
		UpdatedBy:   actor.UID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.deps.Docs.Create(ctx, item); err != nil {
		return DocItem{}, 0, "", err
	}
	return mapDoc(*item, true), 0, "成功！", nil
}

func (s *Service) Update(ctx context.Context, in UpdateInput) (DocItem, int64, string, error) {
	item, err := s.deps.Docs.Get(ctx, in.ID)
	if err != nil {
		return DocItem{}, 0, "", err
	}
	if item == nil {
		return DocItem{}, 404, "文档不存在", nil
	}
	if code, msg, err := s.validateScope(ctx, Scope{WorkspaceID: item.WorkspaceID, ProjectID: item.ProjectID}); code != 0 || err != nil {
		return DocItem{}, code, msg, err
	}
	actor, err := s.actorForScope(ctx, Scope{WorkspaceID: item.WorkspaceID, ProjectID: item.ProjectID}, in.Actor)
	if err != nil {
		return DocItem{}, 0, "", err
	}
	if code, msg := s.canWrite(actor); code != 0 {
		return DocItem{}, code, msg, nil
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return DocItem{}, 400, "文档标题不能为空", nil
	}
	docType := strings.TrimSpace(in.DocType)
	if docType == "" {
		docType = DocTypeMarkdown
	}
	updates := bson.M{
		"title":      title,
		"slug":       strings.TrimSpace(in.Slug),
		"content_md": in.ContentMD,
		"doc_type":   docType,
		"tags":       in.Tags,
		"updated_by": actor.UID,
		"updated_at": time.Now().Unix(),
	}
	if err := s.deps.Docs.Update(ctx, item.ID, updates); err != nil {
		return DocItem{}, 0, "", err
	}
	return s.Get(ctx, GetInput{ID: item.ID, Actor: actor})
}

func (s *Service) Move(ctx context.Context, in MoveInput) (DocItem, int64, string, error) {
	item, err := s.deps.Docs.Get(ctx, in.ID)
	if err != nil {
		return DocItem{}, 0, "", err
	}
	if item == nil {
		return DocItem{}, 404, "文档不存在", nil
	}
	if code, msg, err := s.validateScope(ctx, Scope{WorkspaceID: item.WorkspaceID, ProjectID: item.ProjectID}); code != 0 || err != nil {
		return DocItem{}, code, msg, err
	}
	actor, err := s.actorForScope(ctx, Scope{WorkspaceID: item.WorkspaceID, ProjectID: item.ProjectID}, in.Actor)
	if err != nil {
		return DocItem{}, 0, "", err
	}
	if code, msg := s.canWrite(actor); code != 0 {
		return DocItem{}, code, msg, nil
	}
	if in.ParentID == item.ID {
		return DocItem{}, 400, "父文档不能是当前文档", nil
	}
	updates := bson.M{
		"parent_id":  in.ParentID,
		"sort":       in.Sort,
		"updated_by": actor.UID,
		"updated_at": time.Now().Unix(),
	}
	if err := s.deps.Docs.Update(ctx, item.ID, updates); err != nil {
		return DocItem{}, 0, "", err
	}
	return s.Get(ctx, GetInput{ID: item.ID, Actor: actor})
}

func (s *Service) Delete(ctx context.Context, in DeleteInput) (int64, string, error) {
	item, err := s.deps.Docs.Get(ctx, in.ID)
	if err != nil {
		return 0, "", err
	}
	if item == nil {
		return 404, "文档不存在", nil
	}
	if code, msg, err := s.validateScope(ctx, Scope{WorkspaceID: item.WorkspaceID, ProjectID: item.ProjectID}); code != 0 || err != nil {
		return code, msg, err
	}
	actor, err := s.actorForScope(ctx, Scope{WorkspaceID: item.WorkspaceID, ProjectID: item.ProjectID}, in.Actor)
	if err != nil {
		return 0, "", err
	}
	if code, msg := s.canWrite(actor); code != 0 {
		return code, msg, nil
	}
	if err := s.deps.Docs.SoftDelete(ctx, item.ID, time.Now().Unix()); err != nil {
		return 0, "", err
	}
	return 0, "成功！", nil
}

func (s *Service) validateScope(ctx context.Context, scope Scope) (int64, string, error) {
	if scope.WorkspaceID <= 0 {
		return 400, "工作区id不能为空", nil
	}
	if scope.ProjectID > 0 && s.deps.Projects != nil {
		project, err := s.deps.Projects.Get(ctx, scope.ProjectID)
		if err != nil || project == nil {
			if err != nil {
				return 0, "", err
			}
			return 404, "项目不存在", nil
		}
		if project.GroupID != scope.WorkspaceID {
			return 400, "项目不属于工作区", nil
		}
	}
	if s.deps.Groups != nil {
		group, err := s.deps.Groups.Get(ctx, scope.WorkspaceID)
		if err != nil || group == nil {
			if err != nil {
				return 0, "", err
			}
			return 404, "工作区不存在", nil
		}
	}
	return 0, "成功！", nil
}

func (s *Service) actorForScope(ctx context.Context, scope Scope, actor Actor) (Actor, error) {
	if actor.UserRole == RoleAdmin || actor.ScopeRole != "" {
		return actor, nil
	}
	if scope.ProjectID > 0 && s.deps.Projects != nil {
		project, err := s.deps.Projects.Get(ctx, scope.ProjectID)
		if err != nil {
			return actor, err
		}
		if project != nil {
			for _, member := range project.Members {
				if member.UID == actor.UID {
					actor.ScopeRole = member.Role
					return actor, nil
				}
			}
		}
	}
	if s.deps.Groups != nil {
		group, err := s.deps.Groups.Get(ctx, scope.WorkspaceID)
		if err != nil {
			return actor, err
		}
		if group != nil {
			for _, member := range group.Members {
				if member.UID == actor.UID {
					actor.ScopeRole = member.Role
					return actor, nil
				}
			}
			if group.UID == actor.UID {
				actor.ScopeRole = RoleOwner
			}
		}
	}
	return actor, nil
}

func (s *Service) migrateLegacyWiki(ctx context.Context, scope Scope, actor Actor) error {
	if s.deps.Wikis == nil {
		return nil
	}
	existing, err := s.deps.Docs.FirstByScope(ctx, scope.WorkspaceID, scope.ProjectID)
	if err != nil || existing != nil {
		return err
	}
	wiki, err := s.deps.Wikis.Get(ctx, scope.ProjectID)
	if err != nil || wiki == nil {
		return err
	}
	content := strings.TrimSpace(wiki.Markdown)
	if content == "" {
		content = strings.TrimSpace(wiki.Desc)
	}
	if content == "" {
		return nil
	}
	createdBy := wiki.UID
	if createdBy == 0 {
		createdBy = actor.UID
	}
	updatedBy := wiki.EditUID
	if updatedBy == 0 {
		updatedBy = createdBy
	}
	item := &domain.Doc{
		WorkspaceID: scope.WorkspaceID,
		ProjectID:   scope.ProjectID,
		ParentID:    0,
		Title:       "项目 Wiki",
		ContentMD:   content,
		DocType:     DocTypeMarkdown,
		CreatedBy:   createdBy,
		UpdatedBy:   updatedBy,
		CreatedAt:   wiki.AddTime,
		UpdatedAt:   wiki.UpTime,
	}
	return s.deps.Docs.Create(ctx, item)
}

func (s *Service) canRead(actor Actor) (int64, string) {
	if actor.UserRole == RoleAdmin || actor.ScopeRole == RoleAdmin || actor.ScopeRole == RoleOwner || actor.ScopeRole == RoleDev || actor.ScopeRole == RoleGuest {
		return 0, "成功！"
	}
	if actor.UID > 0 && actor.ScopeRole == "" {
		return 0, "成功！"
	}
	return 403, "没有文档访问权限"
}

func (s *Service) canWrite(actor Actor) (int64, string) {
	if actor.UserRole == RoleAdmin || actor.ScopeRole == RoleAdmin || actor.ScopeRole == RoleOwner || actor.ScopeRole == RoleDev {
		return 0, "成功！"
	}
	return 403, "没有文档编辑权限"
}

func mapDocs(items []domain.Doc, includeContent bool) []DocItem {
	out := make([]DocItem, 0, len(items))
	for _, item := range items {
		out = append(out, mapDoc(item, includeContent))
	}
	return out
}

func mapDoc(item domain.Doc, includeContent bool) DocItem {
	docType := item.DocType
	if strings.TrimSpace(docType) == "" {
		docType = DocTypeMarkdown
	}
	out := DocItem{
		ID:          item.ID,
		WorkspaceID: item.WorkspaceID,
		ProjectID:   item.ProjectID,
		ParentID:    item.ParentID,
		Title:       item.Title,
		Slug:        item.Slug,
		DocType:     docType,
		Tags:        item.Tags,
		Sort:        item.Sort,
		CreatedBy:   item.CreatedBy,
		UpdatedBy:   item.UpdatedBy,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
	if includeContent {
		out.ContentMD = item.ContentMD
	}
	return out
}

func defaultSlug(title string) string {
	return strings.Trim(strings.ToLower(strings.ReplaceAll(title, " ", "-")), "-")
}

func scopeName(scope Scope) string {
	return fmt.Sprintf("%d/%d", scope.WorkspaceID, scope.ProjectID)
}
