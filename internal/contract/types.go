package contract

import (
	"context"

	"apimind/internal/domain"
	ifacesvc "apimind/internal/service/interface"
	"go.mongodb.org/mongo-driver/bson"
)

type Source string

const (
	SourceManual  Source = "manual"
	SourceAIAgent Source = "ai_agent"
	SourceCodex   Source = "codex"
	SourceClaude  Source = "claude"
)

type Actor struct {
	UID      int64
	Username string
	Source   Source
}

type Scope struct {
	// Deprecated: MCP tokens authenticate ApiMind access only; data targets are resolved from workspace/project names.
	ProjectIDs map[int64]struct{}
	// Deprecated: MCP tokens authenticate ApiMind access only; data targets are resolved from workspace/project names.
	SpaceIDs map[int64]struct{}
	// Deprecated: project authorization is no longer scoped by token data fields.
	TrustedAllProjects bool
}

type RequestContext struct {
	Actor Actor
	Scope Scope
}

type ChangeMeta struct {
	Source        Source
	AgentProvider string
	ChangeReason  string
	ChangeSummary string
}

type PageInput struct {
	Page  int64
	Limit int64
}

type Clock interface {
	NowUnix() int64
}

type GroupStore interface {
	Get(ctx context.Context, id int64) (*domain.Group, error)
	ListPublic(ctx context.Context) ([]domain.Group, error)
	Search(ctx context.Context, keyword string, limit int64) ([]domain.Group, error)
}

type ProjectStore interface {
	Get(ctx context.Context, id int64) (*domain.Project, error)
	ListByGroupWithPaging(ctx context.Context, groupID, page, limit int64) ([]domain.Project, error)
	Search(ctx context.Context, keyword string, limit int64) ([]domain.Project, error)
}

type CategoryStore interface {
	Create(ctx context.Context, cat *domain.InterfaceCategory) error
	Get(ctx context.Context, id int64) (*domain.InterfaceCategory, error)
	FindByProjectAndName(ctx context.Context, projectID int64, name string) (*domain.InterfaceCategory, error)
	ListByProject(ctx context.Context, projectID int64) ([]domain.InterfaceCategory, error)
	Update(ctx context.Context, id int64, updates bson.M) error
}

type InterfaceStore interface {
	Create(ctx context.Context, iface *domain.Interface) error
	Get(ctx context.Context, id int64) (*domain.Interface, error)
	FindByPath(ctx context.Context, projectID int64, path, method string, projection bson.M) ([]domain.Interface, error)
	ListByProjectWithPage(ctx context.Context, projectID, page, limit int64) ([]domain.Interface, error)
	ListByCategoryWithPage(ctx context.Context, catID, page, limit int64) ([]domain.Interface, error)
	SearchByProject(ctx context.Context, projectID int64, keyword string, limit int64) ([]domain.Interface, error)
	Update(ctx context.Context, id int64, updateFields bson.M) error
}

type LogStore interface {
	Create(ctx context.Context, log *domain.Log) error
}

type InterfaceService interface {
	Add(ctx context.Context, input ifacesvc.AddInput) (*domain.Interface, int64, string, error)
	Update(ctx context.Context, input ifacesvc.UpdateInput) (int64, string, error)
}

type Deps struct {
	Groups           GroupStore
	Projects         ProjectStore
	Categories       CategoryStore
	Interfaces       InterfaceStore
	Logs             LogStore
	InterfaceService InterfaceService
	Clock            Clock
}

type Service struct {
	deps Deps
}

func NewService(deps Deps) *Service {
	return &Service{deps: deps}
}

type PingResult struct {
	OK bool `json:"ok"`
}

type Space struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	UpdatedAt   int64  `json:"updated_at"`
}

type Project struct {
	ID        int64  `json:"id"`
	SpaceID   int64  `json:"space_id"`
	Name      string `json:"name"`
	BasePath  string `json:"base_path,omitempty"`
	Desc      string `json:"desc,omitempty"`
	Kind      string `json:"kind,omitempty"`
	UpdatedAt int64  `json:"updated_at"`
}

type Group struct {
	ID            int64  `json:"id"`
	ProjectID     int64  `json:"project_id"`
	Name          string `json:"name"`
	Desc          string `json:"desc,omitempty"`
	Source        string `json:"source,omitempty"`
	AgentProvider string `json:"agent_provider,omitempty"`
	UpdatedAt     int64  `json:"updated_at"`
}

type Interface struct {
	ID            int64  `json:"id"`
	ProjectID     int64  `json:"project_id"`
	GroupID       int64  `json:"group_id"`
	Title         string `json:"title"`
	Path          string `json:"path"`
	Method        string `json:"method"`
	Status        string `json:"status"`
	Source        string `json:"source,omitempty"`
	AgentProvider string `json:"agent_provider,omitempty"`
	UpdatedAt     int64  `json:"updated_at"`
}

type InterfaceDetail struct {
	Interface
	Desc                string                        `json:"desc,omitempty"`
	Markdown            string                        `json:"markdown,omitempty"`
	ReqQuery            []domain.InterfaceKeyValue    `json:"req_query,omitempty"`
	ReqHeaders          []domain.InterfaceKeyValue    `json:"req_headers,omitempty"`
	ReqParams           []domain.InterfaceSimpleParam `json:"req_params,omitempty"`
	ReqBodyType         string                        `json:"req_body_type,omitempty"`
	ReqBodyIsJSONSchema bool                          `json:"req_body_is_json_schema"`
	ReqBodyForm         []domain.InterfaceKeyValue    `json:"req_body_form,omitempty"`
	ReqBodyOther        string                        `json:"req_body_other,omitempty"`
	ResBodyType         string                        `json:"res_body_type,omitempty"`
	ResBody             string                        `json:"res_body,omitempty"`
	ResBodyIsJSONSchema bool                          `json:"res_body_is_json_schema"`
}

type ListSpacesInput struct {
	Keyword string
	PageInput
}
type GetSpaceInput struct{ ID int64 }
type SearchSpacesInput struct {
	Keyword string
	Limit   int64
}
type ListSpacesResult struct {
	Items []Space `json:"items"`
}

type ListProjectsInput struct {
	SpaceID int64
	Keyword string
	PageInput
}
type GetProjectInput struct{ ID int64 }
type SearchProjectsInput struct {
	Keyword string
	Limit   int64
}
type ListProjectsResult struct {
	Items []Project `json:"items"`
}

type ListGroupsInput struct{ ProjectID int64 }
type GetGroupInput struct{ ID int64 }
type CreateGroupInput struct {
	ProjectID int64
	Name      string
	Desc      string
}
type UpdateGroupInput struct {
	ID   int64
	Name string
	Desc string
}
type UpsertGroupInput struct {
	ID        int64
	ProjectID int64
	Name      string
	Desc      string
}
type ListGroupsResult struct {
	Items []Group `json:"items"`
}
type UpsertGroupResult struct {
	Action string `json:"action"`
	Group  Group  `json:"group"`
}

type ListInterfacesInput struct {
	ProjectID int64
	GroupID   int64
	PageInput
}
type GetInterfaceInput struct{ ID int64 }
type SearchInterfacesInput struct {
	ProjectID int64
	Keyword   string
	Limit     int64
}
type CreateInterfaceInput struct {
	ProjectID           int64
	GroupID             int64
	Title               string
	Path                string
	Method              string
	Description         string
	Desc                string
	Markdown            string
	Status              string
	ReqQuery            []domain.InterfaceKeyValue
	ReqHeaders          []domain.InterfaceKeyValue
	ReqParams           []domain.InterfaceSimpleParam
	ReqBodyType         string
	ReqBodyForm         []domain.InterfaceKeyValue
	ReqBodyOther        string
	ReqBodyIsJSONSchema bool
	RequestSchema       map[string]any
	RequestExample      any
	ResBodyType         string
	ResBody             string
	ResBodyIsJSONSchema bool
	ResponseSchema      map[string]any
	ResponseExample     any
	CustomFieldValue    string
	APIOpened           bool
	Tag                 []string
}
type UpdateInterfaceInput struct {
	ID                  int64
	Fields              bson.M
	GroupID             int64
	Title               string
	Path                string
	Method              string
	Description         string
	Desc                string
	Markdown            string
	Status              string
	ReqQuery            []domain.InterfaceKeyValue
	ReqHeaders          []domain.InterfaceKeyValue
	ReqParams           []domain.InterfaceSimpleParam
	ReqBodyType         string
	ReqBodyForm         []domain.InterfaceKeyValue
	ReqBodyOther        string
	ReqBodyIsJSONSchema *bool
	RequestSchema       map[string]any
	RequestExample      any
	ResBodyType         string
	ResBody             string
	ResBodyIsJSONSchema *bool
	ResponseSchema      map[string]any
	ResponseExample     any
	CustomFieldValue    string
	APIOpened           *bool
	Tag                 []string
}
type UpsertInterfaceInput struct {
	ID int64
	CreateInterfaceInput
}
type BatchInterfaceInput struct {
	Title           string
	Path            string
	Method          string
	Description     string
	Markdown        string
	Status          string
	ReqQuery        []domain.InterfaceKeyValue
	ReqHeaders      []domain.InterfaceKeyValue
	ReqParams       []domain.InterfaceSimpleParam
	ReqBodyForm     []domain.InterfaceKeyValue
	RequestSchema   map[string]any
	RequestExample  any
	ResponseSchema  map[string]any
	ResponseExample any
	APIOpened       bool
	Tag             []string
}
type UpsertInterfacesBatchInput struct {
	ProjectID int64
	GroupID   int64
	Items     []BatchInterfaceInput
}
type UpsertInterfacesBatchItemResult struct {
	Title                string       `json:"title"`
	Method               string       `json:"method"`
	Path                 string       `json:"path"`
	InterfaceID          int64        `json:"interface_id,omitempty"`
	Operation            string       `json:"operation"`
	RequestSchemaStatus  SchemaStatus `json:"request_schema_status,omitempty"`
	ResponseSchemaStatus SchemaStatus `json:"response_schema_status,omitempty"`
	PreviousCat          string       `json:"previous_cat,omitempty"`
	CatMoved             bool         `json:"cat_moved,omitempty"`
	Warning              string       `json:"warning,omitempty"`
	Error                string       `json:"error,omitempty"`
}
type UpsertInterfacesBatchResult struct {
	Created int64                             `json:"created"`
	Updated int64                             `json:"updated"`
	Failed  int64                             `json:"failed"`
	Items   []UpsertInterfacesBatchItemResult `json:"items"`
}
type ListInterfacesResult struct {
	Items []Interface `json:"items"`
}
type UpsertInterfaceResult struct {
	Action               string          `json:"action"`
	Interface            InterfaceDetail `json:"interface"`
	RequestSchemaStatus  SchemaStatus    `json:"request_schema_status,omitempty"`
	ResponseSchemaStatus SchemaStatus    `json:"response_schema_status,omitempty"`
	Warning              string          `json:"warning,omitempty"`
}
