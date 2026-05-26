package template

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"

	"apimind/internal/domain"
)

const (
	SystemWorkspaceName = "_system"
	SystemTemplatesName = "_templates"

	ProjectKindTemplate = "template"
)

type TemplateDocument struct {
	ID          int64  `json:"id"`
	Key         string `json:"key"`
	Title       string `json:"title"`
	Category    string `json:"category,omitempty"`
	CategoryID  int64  `json:"category_id,omitempty"`
	AssetType   string `json:"asset_type"`
	Description string `json:"description,omitempty"`
	Markdown    string `json:"markdown"`
	Source      string `json:"source"`
	UpdatedAt   int64  `json:"updated_at"`
}

type TemplateProject struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Workspace   string `json:"workspace"`
	WorkspaceID int64  `json:"workspace_id"`
	Kind        string `json:"kind"`
	ProjectType string `json:"project_type"`
	Source      string `json:"source"`
}

type ListProjectsInput struct{}

type ListInput struct {
	Category  string
	AssetType string
	Keyword   string
	Limit     int64
}

type GetInput struct {
	Key string
}

type UpdateInput struct {
	ActorUID        int64
	Key             string
	Title           string
	Description     string
	Markdown        string
	ChangeReason    string
	ChangeSummary   string
	ForbiddenFields []string
}

type GroupStore interface {
	FindByName(ctx context.Context, name string) (*domain.Group, error)
}

type ProjectStore interface {
	FindByGroupAndName(ctx context.Context, groupID int64, name string) (*domain.Project, error)
}

type CategoryStore interface {
	Get(ctx context.Context, id int64) (*domain.InterfaceCategory, error)
	ListByProject(ctx context.Context, projectID int64) ([]domain.InterfaceCategory, error)
}

type InterfaceStore interface {
	FindByTemplateKey(ctx context.Context, projectID int64, key string) (*domain.Interface, error)
	ListTemplates(ctx context.Context, projectID int64, assetType, keyword string, limit int64) ([]domain.Interface, error)
	Update(ctx context.Context, id int64, updateFields bson.M) error
}

type UserStore interface {
	FindByID(ctx context.Context, id int64) (*domain.User, error)
}
