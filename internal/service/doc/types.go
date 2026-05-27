package doc

import (
	"context"

	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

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

type Scope struct {
	WorkspaceID int64
	ProjectID   int64
}

type Actor struct {
	UID       int64
	Username  string
	UserRole  string
	ScopeRole string
}

type DocItem struct {
	ID          int64    `json:"id"`
	WorkspaceID int64    `json:"workspace_id"`
	ProjectID   int64    `json:"project_id"`
	ParentID    int64    `json:"parent_id"`
	Title       string   `json:"title"`
	Slug        string   `json:"slug,omitempty"`
	ContentMD   string   `json:"content_md,omitempty"`
	DocType     string   `json:"doc_type"`
	Tags        []string `json:"tags,omitempty"`
	Sort        int64    `json:"sort"`
	CreatedBy   int64    `json:"created_by"`
	UpdatedBy   int64    `json:"updated_by"`
	CreatedAt   int64    `json:"created_at"`
	UpdatedAt   int64    `json:"updated_at"`
}

type ListInput struct {
	Scope Scope
	Actor Actor
}

type GetInput struct {
	ID    int64
	Actor Actor
}

type CreateInput struct {
	Scope     Scope
	ParentID  int64
	Title     string
	Slug      string
	ContentMD string
	DocType   string
	Tags      []string
	Sort      int64
	Actor     Actor
}

type UpdateInput struct {
	ID        int64
	Title     string
	Slug      string
	ContentMD string
	DocType   string
	Tags      []string
	Actor     Actor
}

type MoveInput struct {
	ID       int64
	ParentID int64
	Sort     int64
	Actor    Actor
}

type DeleteInput struct {
	ID    int64
	Actor Actor
}

type Store interface {
	ListByScope(ctx context.Context, workspaceID, projectID int64) ([]domain.Doc, error)
	Get(ctx context.Context, id int64) (*domain.Doc, error)
	FirstByScope(ctx context.Context, workspaceID, projectID int64) (*domain.Doc, error)
	Create(ctx context.Context, doc *domain.Doc) error
	Update(ctx context.Context, id int64, updates bson.M) error
	SoftDelete(ctx context.Context, id, deletedAt int64) error
}

type GroupStore interface {
	Get(ctx context.Context, id int64) (*domain.Group, error)
}

type ProjectStore interface {
	Get(ctx context.Context, id int64) (*domain.Project, error)
	FindByGroupAndKind(ctx context.Context, groupID int64, kind string) (*domain.Project, error)
	ListByGroup(ctx context.Context, groupID int64) ([]domain.Project, error)
	Create(ctx context.Context, project *domain.Project) error
}

type WikiStore interface {
	Get(ctx context.Context, projectID int64) (*domain.Wiki, error)
}

type Deps struct {
	Docs     Store
	Groups   GroupStore
	Projects ProjectStore
	Wikis    WikiStore
}
