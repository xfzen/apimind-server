package mcp

import (
	"context"
	"errors"
	"strings"

	"apimind/internal/contract"
	"apimind/internal/domain"
	docsvc "apimind/internal/service/doc"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type changeMetaInput struct {
	Source        string `json:"source" jsonschema:"write source, for agent writes use ai_agent"`
	AgentProvider string `json:"agent_provider" jsonschema:"agent provider for this write, such as codex, claude, gemini, or gpt"`
	ChangeReason  string `json:"change_reason" jsonschema:"change reason for this write"`
	ChangeSummary string `json:"change_summary" jsonschema:"short summary of this write"`
}

type emptyInput struct{}

type listWorkspacesInput struct {
	Keyword string `json:"keyword,omitempty" jsonschema:"optional workspace name keyword"`
	Limit   int64  `json:"limit,omitempty" jsonschema:"maximum number of items"`
}

type workspaceInput struct {
	Workspace string `json:"workspace" jsonschema:"workspace name"`
}

type listProjectsInput struct {
	Workspace string `json:"workspace" jsonschema:"workspace name"`
	Keyword   string `json:"keyword,omitempty" jsonschema:"optional project name keyword"`
	Page      int64  `json:"page,omitempty" jsonschema:"page number"`
	Limit     int64  `json:"limit,omitempty" jsonschema:"maximum number of items"`
}

type projectInput struct {
	Workspace string `json:"workspace" jsonschema:"workspace name"`
	Project   string `json:"project" jsonschema:"project name"`
}

type catInput struct {
	Workspace string `json:"workspace" jsonschema:"workspace name"`
	Project   string `json:"project" jsonschema:"project name"`
	Cat       string `json:"cat" jsonschema:"interface cat name"`
}

type upsertCatInput struct {
	Workspace string `json:"workspace" jsonschema:"workspace name"`
	Project   string `json:"project" jsonschema:"project name"`
	Cat       string `json:"cat" jsonschema:"interface cat name"`
	Desc      string `json:"desc,omitempty" jsonschema:"cat description"`
	changeMetaInput
}

type updateCatInput struct {
	Workspace string `json:"workspace" jsonschema:"workspace name"`
	Project   string `json:"project" jsonschema:"project name"`
	Cat       string `json:"cat" jsonschema:"current interface cat name"`
	NewCat    string `json:"new_cat,omitempty" jsonschema:"new interface cat name"`
	Desc      string `json:"desc,omitempty" jsonschema:"cat description"`
	changeMetaInput
}

type listInterfacesInput struct {
	Workspace string `json:"workspace" jsonschema:"workspace name"`
	Project   string `json:"project" jsonschema:"project name"`
	Cat       string `json:"cat,omitempty" jsonschema:"optional interface cat name"`
	Page      int64  `json:"page,omitempty" jsonschema:"page number"`
	Limit     int64  `json:"limit,omitempty" jsonschema:"page size"`
}

type searchInterfacesInput struct {
	Workspace string `json:"workspace" jsonschema:"workspace name"`
	Project   string `json:"project" jsonschema:"project name"`
	Keyword   string `json:"keyword" jsonschema:"keyword"`
	Limit     int64  `json:"limit,omitempty" jsonschema:"maximum number of items"`
}

type interfaceRefInput struct {
	Workspace string `json:"workspace" jsonschema:"workspace name"`
	Project   string `json:"project" jsonschema:"project name"`
	Method    string `json:"method" jsonschema:"HTTP method"`
	Path      string `json:"path" jsonschema:"interface path"`
}

type upsertInterfaceInput struct {
	Workspace           string                        `json:"workspace" jsonschema:"workspace name"`
	Project             string                        `json:"project" jsonschema:"project name"`
	Cat                 string                        `json:"cat" jsonschema:"interface cat name"`
	Title               string                        `json:"title" jsonschema:"interface title"`
	Path                string                        `json:"path" jsonschema:"interface path"`
	Method              string                        `json:"method" jsonschema:"HTTP method"`
	Description         string                        `json:"description,omitempty" jsonschema:"interface description"`
	Desc                string                        `json:"desc,omitempty" jsonschema:"description"`
	Markdown            string                        `json:"markdown,omitempty" jsonschema:"markdown documentation"`
	Status              string                        `json:"status,omitempty" jsonschema:"interface status"`
	ReqQuery            []domain.InterfaceKeyValue    `json:"req_query,omitempty" jsonschema:"query parameters"`
	ReqHeaders          []domain.InterfaceKeyValue    `json:"req_headers,omitempty" jsonschema:"request headers"`
	ReqParams           []domain.InterfaceSimpleParam `json:"req_params,omitempty" jsonschema:"path parameters"`
	ReqBodyType         string                        `json:"req_body_type,omitempty" jsonschema:"request body type"`
	ReqBodyForm         []domain.InterfaceKeyValue    `json:"req_body_form,omitempty" jsonschema:"request form fields"`
	ReqBodyOther        string                        `json:"req_body_other,omitempty" jsonschema:"raw request body or schema"`
	ReqBodyIsJSONSchema bool                          `json:"req_body_is_json_schema,omitempty" jsonschema:"whether req_body_other is JSON schema"`
	RequestSchema       map[string]any                `json:"request_schema,omitempty" jsonschema:"structured JSON Schema object for request body"`
	RequestExample      any                           `json:"request_example,omitempty" jsonschema:"request example payload, stored separately from schema"`
	ResBodyType         string                        `json:"res_body_type,omitempty" jsonschema:"response body type"`
	ResBody             string                        `json:"res_body,omitempty" jsonschema:"response body or schema"`
	ResBodyIsJSONSchema bool                          `json:"res_body_is_json_schema,omitempty" jsonschema:"whether res_body is JSON schema"`
	ResponseSchema      map[string]any                `json:"response_schema,omitempty" jsonschema:"structured JSON Schema object for response body"`
	ResponseExample     any                           `json:"response_example,omitempty" jsonschema:"response example payload, stored separately from schema"`
	APIOpened           bool                          `json:"api_opened,omitempty" jsonschema:"whether API is opened"`
	Tag                 []string                      `json:"tag,omitempty" jsonschema:"tags"`
	changeMetaInput
}

type batchInterfaceInput struct {
	Title           string                        `json:"title" jsonschema:"interface title"`
	Path            string                        `json:"path" jsonschema:"interface path"`
	Method          string                        `json:"method" jsonschema:"HTTP method"`
	Description     string                        `json:"description,omitempty" jsonschema:"interface description"`
	Markdown        string                        `json:"markdown,omitempty" jsonschema:"markdown documentation"`
	Status          string                        `json:"status,omitempty" jsonschema:"interface status"`
	ReqQuery        []domain.InterfaceKeyValue    `json:"req_query,omitempty" jsonschema:"query parameters"`
	ReqHeaders      []domain.InterfaceKeyValue    `json:"req_headers,omitempty" jsonschema:"request headers"`
	ReqParams       []domain.InterfaceSimpleParam `json:"req_params,omitempty" jsonschema:"path parameters"`
	ReqBodyForm     []domain.InterfaceKeyValue    `json:"req_body_form,omitempty" jsonschema:"request form fields"`
	RequestSchema   map[string]any                `json:"request_schema,omitempty" jsonschema:"structured JSON Schema object for request body"`
	RequestExample  any                           `json:"request_example,omitempty" jsonschema:"request example payload, stored separately from schema"`
	ResponseSchema  map[string]any                `json:"response_schema,omitempty" jsonschema:"structured JSON Schema object for response body"`
	ResponseExample any                           `json:"response_example,omitempty" jsonschema:"response example payload, stored separately from schema"`
	APIOpened       bool                          `json:"api_opened,omitempty" jsonschema:"whether API is opened"`
	Tag             []string                      `json:"tag,omitempty" jsonschema:"tags"`
}

type upsertInterfacesBatchInput struct {
	Workspace  string                `json:"workspace" jsonschema:"workspace name"`
	Project    string                `json:"project" jsonschema:"project name"`
	Cat        string                `json:"cat" jsonschema:"interface cat name"`
	Interfaces []batchInterfaceInput `json:"interfaces" jsonschema:"interfaces to upsert under the same cat"`
	changeMetaInput
}

type workspaceOutput struct {
	Workspace   string `json:"workspace"`
	Description string `json:"description,omitempty"`
	UpdatedAt   int64  `json:"updated_at"`
}

type listWorkspacesOutput struct {
	Items []workspaceOutput `json:"items"`
}

type projectOutput struct {
	Workspace string `json:"workspace"`
	Project   string `json:"project"`
	BasePath  string `json:"base_path,omitempty"`
	Desc      string `json:"desc,omitempty"`
	Kind      string `json:"kind,omitempty"`
	UpdatedAt int64  `json:"updated_at"`
}

type listProjectsOutput struct {
	Items []projectOutput `json:"items"`
}

type catOutput struct {
	Workspace     string `json:"workspace"`
	Project       string `json:"project"`
	Cat           string `json:"cat"`
	Desc          string `json:"desc,omitempty"`
	Source        string `json:"source,omitempty"`
	AgentProvider string `json:"agent_provider,omitempty"`
	UpdatedAt     int64  `json:"updated_at"`
}

type listCatsOutput struct {
	Items []catOutput `json:"items"`
}

type upsertCatOutput struct {
	Action string    `json:"action"`
	Cat    catOutput `json:"cat"`
}

type interfaceOutput struct {
	Workspace     string `json:"workspace"`
	Project       string `json:"project"`
	Cat           string `json:"cat,omitempty"`
	Title         string `json:"title"`
	Path          string `json:"path"`
	Method        string `json:"method"`
	Status        string `json:"status,omitempty"`
	Source        string `json:"source,omitempty"`
	AgentProvider string `json:"agent_provider,omitempty"`
	UpdatedAt     int64  `json:"updated_at"`
}

type interfaceDetailOutput struct {
	interfaceOutput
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

type listInterfacesOutput struct {
	Items []interfaceOutput `json:"items"`
}

type upsertInterfaceOutput struct {
	Action               string                `json:"action"`
	Interface            interfaceDetailOutput `json:"interface"`
	RequestSchemaStatus  contract.SchemaStatus `json:"request_schema_status,omitempty"`
	ResponseSchemaStatus contract.SchemaStatus `json:"response_schema_status,omitempty"`
	Warning              string                `json:"warning,omitempty"`
}

type upsertInterfacesBatchOutput = contract.UpsertInterfacesBatchResult

type docCenterInput struct {
	Workspace string `json:"workspace" jsonschema:"workspace name"`
}

type listDocsInput struct {
	Workspace string `json:"workspace" jsonschema:"workspace name"`
	Keyword   string `json:"keyword,omitempty" jsonschema:"optional title, slug, or tag keyword"`
	Limit     int64  `json:"limit,omitempty" jsonschema:"maximum number of docs"`
}

type docRefInput struct {
	Workspace string `json:"workspace" jsonschema:"workspace name"`
	Slug      string `json:"slug,omitempty" jsonschema:"doc slug in the workspace doc center"`
	Title     string `json:"title,omitempty" jsonschema:"doc title in the workspace doc center"`
}

type upsertDocInput struct {
	Workspace    string   `json:"workspace" jsonschema:"workspace name"`
	BoundProject string   `json:"bound_project" jsonschema:"local apimind-contract.yaml project name used as the doc write boundary"`
	Title        string   `json:"title" jsonschema:"doc title"`
	Slug         string   `json:"slug,omitempty" jsonschema:"doc slug in the workspace doc center"`
	ParentTitle  string   `json:"parent_title,omitempty" jsonschema:"target first-level doc group title"`
	ParentSlug   string   `json:"parent_slug,omitempty" jsonschema:"optional target first-level doc group slug"`
	ContentMD    string   `json:"content_md" jsonschema:"Markdown document content"`
	DocType      string   `json:"doc_type,omitempty" jsonschema:"doc type, defaults to markdown"`
	Tags         []string `json:"tags,omitempty" jsonschema:"doc tags, for example template"`
	Sort         int64    `json:"sort,omitempty" jsonschema:"sort order inside the doc center"`
	changeMetaInput
}

type docCenterOutput struct {
	Workspace string `json:"workspace"`
	Project   string `json:"project"`
	Kind      string `json:"kind"`
}

type docOutput struct {
	Workspace string   `json:"workspace"`
	Project   string   `json:"project"`
	Title     string   `json:"title"`
	Slug      string   `json:"slug,omitempty"`
	Parent    string   `json:"parent,omitempty"`
	ContentMD string   `json:"content_md,omitempty"`
	DocType   string   `json:"doc_type"`
	Tags      []string `json:"tags,omitempty"`
	Sort      int64    `json:"sort"`
	UpdatedAt int64    `json:"updated_at"`
}

type listDocsOutput struct {
	Items []docOutput `json:"items"`
}

type upsertDocOutput struct {
	Action string    `json:"action"`
	Doc    docOutput `json:"doc"`
}

type resolvedProject struct {
	Workspace contract.Space
	Project   contract.Project
}

type resolvedCat struct {
	resolvedProject
	Cat contract.Group
}

func toolDefinition(name, description string, readOnly bool) *mcpsdk.Tool {
	return &mcpsdk.Tool{
		Name:        name,
		Description: description,
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: readOnly},
	}
}

func registerTools(srv *mcpsdk.Server, contracts *contract.Service, docs *docsvc.Service, resolveRequestContext requestContextResolver) {
	mcpsdk.AddTool(srv, toolDefinition("ping", "Check ApiMind MCP contract service health", true), func(ctx context.Context, req *mcpsdk.CallToolRequest, in emptyInput) (*mcpsdk.CallToolResult, contract.PingResult, error) {
		return nil, contracts.Ping(ctx), nil
	})
	mcpsdk.AddTool(srv, toolDefinition("list_workspaces", "List or search read-only ApiMind workspaces by name", true), func(ctx context.Context, req *mcpsdk.CallToolRequest, in listWorkspacesInput) (*mcpsdk.CallToolResult, listWorkspacesOutput, error) {
		rc, err := resolveRequestContext(ctx, req)
		if err != nil {
			return nil, listWorkspacesOutput{}, err
		}
		out, err := mustService(contracts).ListSpaces(ctx, rc, contract.ListSpacesInput{Keyword: in.Keyword, PageInput: contract.PageInput{Limit: in.Limit}})
		if err != nil {
			return nil, listWorkspacesOutput{}, err
		}
		return nil, mapWorkspaces(out.Items), nil
	})
	mcpsdk.AddTool(srv, toolDefinition("get_workspace", "Get a read-only ApiMind workspace by name", true), func(ctx context.Context, req *mcpsdk.CallToolRequest, in workspaceInput) (*mcpsdk.CallToolResult, workspaceOutput, error) {
		rc, err := resolveRequestContext(ctx, req)
		if err != nil {
			return nil, workspaceOutput{}, err
		}
		space, err := resolveWorkspace(ctx, contracts, rc, in.Workspace)
		if err != nil {
			return nil, workspaceOutput{}, err
		}
		return nil, mapWorkspace(space), nil
	})
	mcpsdk.AddTool(srv, toolDefinition("list_projects", "List ApiMind projects inside a workspace by workspace and project names", true), func(ctx context.Context, req *mcpsdk.CallToolRequest, in listProjectsInput) (*mcpsdk.CallToolResult, listProjectsOutput, error) {
		rc, err := resolveRequestContext(ctx, req)
		if err != nil {
			return nil, listProjectsOutput{}, err
		}
		space, err := resolveWorkspace(ctx, contracts, rc, in.Workspace)
		if err != nil {
			return nil, listProjectsOutput{}, err
		}
		out, err := mustService(contracts).ListProjects(ctx, rc, contract.ListProjectsInput{SpaceID: space.ID, PageInput: contract.PageInput{Page: in.Page, Limit: in.Limit}})
		if err != nil {
			return nil, listProjectsOutput{}, err
		}
		projects := filterProjectsByKeyword(out.Items, in.Keyword)
		return nil, mapProjects(space, projects), nil
	})
	mcpsdk.AddTool(srv, toolDefinition("get_project", "Get a read-only ApiMind project by workspace and project names", true), func(ctx context.Context, req *mcpsdk.CallToolRequest, in projectInput) (*mcpsdk.CallToolResult, projectOutput, error) {
		rc, err := resolveRequestContext(ctx, req)
		if err != nil {
			return nil, projectOutput{}, err
		}
		resolved, err := resolveProject(ctx, contracts, rc, in.Workspace, in.Project)
		if err != nil {
			return nil, projectOutput{}, err
		}
		return nil, mapProject(resolved.Workspace, resolved.Project), nil
	})
	mcpsdk.AddTool(srv, toolDefinition("list_cats", "List ApiMind interface cats by workspace and project names", true), func(ctx context.Context, req *mcpsdk.CallToolRequest, in projectInput) (*mcpsdk.CallToolResult, listCatsOutput, error) {
		rc, err := resolveRequestContext(ctx, req)
		if err != nil {
			return nil, listCatsOutput{}, err
		}
		resolved, err := resolveProject(ctx, contracts, rc, in.Workspace, in.Project)
		if err != nil {
			return nil, listCatsOutput{}, err
		}
		out, err := mustService(contracts).ListGroups(ctx, rc, contract.ListGroupsInput{ProjectID: resolved.Project.ID})
		if err != nil {
			return nil, listCatsOutput{}, err
		}
		return nil, mapCats(resolved, out.Items), nil
	})
	mcpsdk.AddTool(srv, toolDefinition("get_cat", "Get an ApiMind interface cat by workspace, project, and cat names", true), func(ctx context.Context, req *mcpsdk.CallToolRequest, in catInput) (*mcpsdk.CallToolResult, catOutput, error) {
		rc, err := resolveRequestContext(ctx, req)
		if err != nil {
			return nil, catOutput{}, err
		}
		resolved, err := resolveCat(ctx, contracts, rc, in.Workspace, in.Project, in.Cat)
		if err != nil {
			return nil, catOutput{}, err
		}
		return nil, mapCat(resolved.resolvedProject, resolved.Cat), nil
	})
	mcpsdk.AddTool(srv, toolDefinition("upsert_cat", "Create or update an ApiMind interface cat by workspace, project, and cat names", false), func(ctx context.Context, req *mcpsdk.CallToolRequest, in upsertCatInput) (*mcpsdk.CallToolResult, upsertCatOutput, error) {
		rc, meta, err := writeContext(ctx, req, in.changeMetaInput, resolveRequestContext)
		if err != nil {
			return nil, upsertCatOutput{}, err
		}
		project, err := resolveProject(ctx, contracts, rc, in.Workspace, in.Project)
		if err != nil {
			return nil, upsertCatOutput{}, err
		}
		out, err := mustService(contracts).UpsertGroup(ctx, rc, contract.UpsertGroupInput{ProjectID: project.Project.ID, Name: in.Cat, Desc: in.Desc}, meta)
		if err != nil {
			return nil, upsertCatOutput{}, err
		}
		return nil, upsertCatOutput{Action: out.Action, Cat: mapCat(project, out.Group)}, nil
	})
	mcpsdk.AddTool(srv, toolDefinition("update_cat", "Update an ApiMind interface cat by workspace, project, and current cat names", false), func(ctx context.Context, req *mcpsdk.CallToolRequest, in updateCatInput) (*mcpsdk.CallToolResult, catOutput, error) {
		rc, meta, err := writeContext(ctx, req, in.changeMetaInput, resolveRequestContext)
		if err != nil {
			return nil, catOutput{}, err
		}
		resolved, err := resolveCat(ctx, contracts, rc, in.Workspace, in.Project, in.Cat)
		if err != nil {
			return nil, catOutput{}, err
		}
		name := in.NewCat
		if strings.TrimSpace(name) == "" {
			name = in.Cat
		}
		out, err := mustService(contracts).UpdateGroup(ctx, rc, contract.UpdateGroupInput{ID: resolved.Cat.ID, Name: name, Desc: in.Desc}, meta)
		if err != nil {
			return nil, catOutput{}, err
		}
		return nil, mapCat(resolved.resolvedProject, out), nil
	})
	mcpsdk.AddTool(srv, toolDefinition("list_interfaces", "List ApiMind interfaces by workspace, project, and optional cat names", true), func(ctx context.Context, req *mcpsdk.CallToolRequest, in listInterfacesInput) (*mcpsdk.CallToolResult, listInterfacesOutput, error) {
		rc, err := resolveRequestContext(ctx, req)
		if err != nil {
			return nil, listInterfacesOutput{}, err
		}
		project, catID, err := resolveProjectAndOptionalCat(ctx, contracts, rc, in.Workspace, in.Project, in.Cat)
		if err != nil {
			return nil, listInterfacesOutput{}, err
		}
		out, err := mustService(contracts).ListInterfaces(ctx, rc, contract.ListInterfacesInput{ProjectID: project.Project.ID, GroupID: catID, PageInput: contract.PageInput{Page: in.Page, Limit: in.Limit}})
		if err != nil {
			return nil, listInterfacesOutput{}, err
		}
		catNames, err := catNameMap(ctx, contracts, rc, project)
		if err != nil {
			return nil, listInterfacesOutput{}, err
		}
		return nil, mapInterfaces(project, catNames, out.Items), nil
	})
	mcpsdk.AddTool(srv, toolDefinition("search_interfaces", "Search ApiMind interfaces by workspace and project names", true), func(ctx context.Context, req *mcpsdk.CallToolRequest, in searchInterfacesInput) (*mcpsdk.CallToolResult, listInterfacesOutput, error) {
		rc, err := resolveRequestContext(ctx, req)
		if err != nil {
			return nil, listInterfacesOutput{}, err
		}
		project, err := resolveProject(ctx, contracts, rc, in.Workspace, in.Project)
		if err != nil {
			return nil, listInterfacesOutput{}, err
		}
		out, err := mustService(contracts).SearchInterfaces(ctx, rc, contract.SearchInterfacesInput{ProjectID: project.Project.ID, Keyword: in.Keyword, Limit: in.Limit})
		if err != nil {
			return nil, listInterfacesOutput{}, err
		}
		catNames, err := catNameMap(ctx, contracts, rc, project)
		if err != nil {
			return nil, listInterfacesOutput{}, err
		}
		return nil, mapInterfaces(project, catNames, out.Items), nil
	})
	mcpsdk.AddTool(srv, toolDefinition("get_interface", "Get an ApiMind interface by workspace, project, method, and path", true), func(ctx context.Context, req *mcpsdk.CallToolRequest, in interfaceRefInput) (*mcpsdk.CallToolResult, interfaceDetailOutput, error) {
		rc, err := resolveRequestContext(ctx, req)
		if err != nil {
			return nil, interfaceDetailOutput{}, err
		}
		project, detail, err := resolveInterface(ctx, contracts, rc, in.Workspace, in.Project, in.Method, in.Path)
		if err != nil {
			return nil, interfaceDetailOutput{}, err
		}
		catNames, err := catNameMap(ctx, contracts, rc, project)
		if err != nil {
			return nil, interfaceDetailOutput{}, err
		}
		return nil, mapInterfaceDetail(project, catNames, detail), nil
	})
	mcpsdk.AddTool(srv, toolDefinition("upsert_interface", "Create or update an ApiMind interface by workspace, project, cat, method, and path", false), func(ctx context.Context, req *mcpsdk.CallToolRequest, in upsertInterfaceInput) (*mcpsdk.CallToolResult, upsertInterfaceOutput, error) {
		rc, meta, err := writeContext(ctx, req, in.changeMetaInput, resolveRequestContext)
		if err != nil {
			return nil, upsertInterfaceOutput{}, err
		}
		cat, err := resolveCat(ctx, contracts, rc, in.Workspace, in.Project, in.Cat)
		if err != nil {
			return nil, upsertInterfaceOutput{}, err
		}
		out, err := mustService(contracts).UpsertInterface(ctx, rc, contract.UpsertInterfaceInput{
			CreateInterfaceInput: toCreateInterfaceInput(in, cat.Project.ID, cat.Cat.ID),
		}, meta)
		if err != nil {
			return nil, upsertInterfaceOutput{}, err
		}
		catNames, err := catNameMap(ctx, contracts, rc, cat.resolvedProject)
		if err != nil {
			return nil, upsertInterfaceOutput{}, err
		}
		return nil, upsertInterfaceOutput{
			Action:               out.Action,
			Interface:            mapInterfaceDetail(cat.resolvedProject, catNames, out.Interface),
			RequestSchemaStatus:  out.RequestSchemaStatus,
			ResponseSchemaStatus: out.ResponseSchemaStatus,
			Warning:              out.Warning,
		}, nil
	})
	mcpsdk.AddTool(srv, toolDefinition("upsert_interfaces_batch", "Batch create or update ApiMind interfaces under one cat by workspace, project, cat, method, and path", false), func(ctx context.Context, req *mcpsdk.CallToolRequest, in upsertInterfacesBatchInput) (*mcpsdk.CallToolResult, upsertInterfacesBatchOutput, error) {
		rc, meta, err := writeContext(ctx, req, in.changeMetaInput, resolveRequestContext)
		if err != nil {
			return nil, upsertInterfacesBatchOutput{}, err
		}
		project, err := resolveProject(ctx, contracts, rc, in.Workspace, in.Project)
		if err != nil {
			return nil, upsertInterfacesBatchOutput{}, err
		}
		cat, err := mustService(contracts).UpsertGroup(ctx, rc, contract.UpsertGroupInput{
			ProjectID: project.Project.ID,
			Name:      in.Cat,
		}, meta)
		if err != nil {
			return nil, upsertInterfacesBatchOutput{}, err
		}
		out, err := mustService(contracts).UpsertInterfacesBatch(ctx, rc, contract.UpsertInterfacesBatchInput{
			ProjectID: project.Project.ID,
			GroupID:   cat.Group.ID,
			Items:     toBatchInterfaceInputs(in.Interfaces),
		}, meta)
		if err != nil {
			return nil, upsertInterfacesBatchOutput{}, err
		}
		return nil, out, nil
	})
	mcpsdk.AddTool(srv, toolDefinition("get_doc_center", "Get or initialize the default document center project for a workspace", false), func(ctx context.Context, req *mcpsdk.CallToolRequest, in docCenterInput) (*mcpsdk.CallToolResult, docCenterOutput, error) {
		rc, err := resolveRequestContext(ctx, req)
		if err != nil {
			return nil, docCenterOutput{}, err
		}
		workspace, project, err := resolveDocCenter(ctx, contracts, docs, rc, in.Workspace)
		if err != nil {
			return nil, docCenterOutput{}, err
		}
		return nil, docCenterOutput{Workspace: workspace.Name, Project: project.Name, Kind: project.Kind}, nil
	})
	mcpsdk.AddTool(srv, toolDefinition("list_docs", "List Markdown docs in a workspace default document center. Template docs are represented as normal docs grouped or tagged as templates.", true), func(ctx context.Context, req *mcpsdk.CallToolRequest, in listDocsInput) (*mcpsdk.CallToolResult, listDocsOutput, error) {
		rc, err := resolveRequestContext(ctx, req)
		if err != nil {
			return nil, listDocsOutput{}, err
		}
		workspace, project, err := resolveDocCenter(ctx, contracts, docs, rc, in.Workspace)
		if err != nil {
			return nil, listDocsOutput{}, err
		}
		items, err := listDocCenterItems(ctx, docs, workspace, project, rc)
		if err != nil {
			return nil, listDocsOutput{}, err
		}
		return nil, mapDocItems(workspace.Name, project.Name, filterDocItems(items, in.Keyword, in.Limit), false), nil
	})
	mcpsdk.AddTool(srv, toolDefinition("search_docs", "Search docs in a workspace default document center by title, slug, or tag", true), func(ctx context.Context, req *mcpsdk.CallToolRequest, in listDocsInput) (*mcpsdk.CallToolResult, listDocsOutput, error) {
		rc, err := resolveRequestContext(ctx, req)
		if err != nil {
			return nil, listDocsOutput{}, err
		}
		workspace, project, err := resolveDocCenter(ctx, contracts, docs, rc, in.Workspace)
		if err != nil {
			return nil, listDocsOutput{}, err
		}
		items, err := listDocCenterItems(ctx, docs, workspace, project, rc)
		if err != nil {
			return nil, listDocsOutput{}, err
		}
		return nil, mapDocItems(workspace.Name, project.Name, filterDocItems(items, in.Keyword, in.Limit), false), nil
	})
	mcpsdk.AddTool(srv, toolDefinition("get_doc", "Get a Markdown doc from a workspace document center by slug or title", true), func(ctx context.Context, req *mcpsdk.CallToolRequest, in docRefInput) (*mcpsdk.CallToolResult, docOutput, error) {
		rc, err := resolveRequestContext(ctx, req)
		if err != nil {
			return nil, docOutput{}, err
		}
		workspace, project, item, err := resolveDocCenterItem(ctx, contracts, docs, rc, in.Workspace, in.Slug, in.Title)
		if err != nil {
			return nil, docOutput{}, err
		}
		out, code, msg, err := mustDocService(docs).Get(ctx, docsvc.GetInput{ID: item.ID, Actor: docActor(rc)})
		if err != nil {
			return nil, docOutput{}, err
		}
		if code != 0 {
			return nil, docOutput{}, serviceCodeError(code, msg)
		}
		if out.ID == 0 {
			return nil, docOutput{}, contract.NotFound("doc not found")
		}
		items, err := listDocCenterItems(ctx, docs, workspace, project, rc)
		if err != nil {
			return nil, docOutput{}, err
		}
		return nil, mapDocItem(workspace.Name, project.Name, parentTitle(item.ParentID, items), out, true), nil
	})
	mcpsdk.AddTool(srv, toolDefinition("upsert_doc", "Create or update one Markdown doc in a workspace document center. Use document groups or tags such as template instead of template-specific tools.", false), func(ctx context.Context, req *mcpsdk.CallToolRequest, in upsertDocInput) (*mcpsdk.CallToolResult, upsertDocOutput, error) {
		rc, meta, err := writeContext(ctx, req, in.changeMetaInput, resolveRequestContext)
		if err != nil {
			return nil, upsertDocOutput{}, err
		}
		if strings.TrimSpace(meta.ChangeReason) == "" || strings.TrimSpace(meta.ChangeSummary) == "" {
			return nil, upsertDocOutput{}, contract.InvalidArgument("change_reason and change_summary are required")
		}
		workspace, project, err := resolveDocCenter(ctx, contracts, docs, rc, in.Workspace)
		if err != nil {
			return nil, upsertDocOutput{}, err
		}
		bound, err := resolveProject(ctx, contracts, rc, in.Workspace, in.BoundProject)
		if err != nil {
			return nil, upsertDocOutput{}, err
		}
		if bound.Workspace.ID != workspace.ID {
			return nil, upsertDocOutput{}, contract.PermissionDenied("bound_project does not belong to workspace")
		}
		if !isNormalMCPProject(bound.Project) {
			return nil, upsertDocOutput{}, contract.PermissionDenied("bound_project must be a normal project")
		}
		if code, msg, err := mustDocService(docs).EnsureWorkspaceDocGroups(ctx, workspace.ID, project.ID, docActor(rc)); code != 0 || err != nil {
			if err != nil {
				return nil, upsertDocOutput{}, err
			}
			return nil, upsertDocOutput{}, serviceCodeError(code, msg)
		}
		items, err := listDocCenterItems(ctx, docs, workspace, project, rc)
		if err != nil {
			return nil, upsertDocOutput{}, err
		}
		parent, err := resolveAllowedDocParent(items, in.ParentTitle, in.ParentSlug, in.BoundProject)
		if err != nil {
			return nil, upsertDocOutput{}, err
		}
		parentID := parent.ID
		parentName := parent.Title
		if strings.TrimSpace(in.DocType) == "" {
			in.DocType = docsvc.DocTypeMarkdown
		}
		existing, found, err := findDocItem(items, in.Slug, in.Title)
		if err != nil {
			return nil, upsertDocOutput{}, err
		}
		if found {
			out, code, msg, err := mustDocService(docs).Update(ctx, docsvc.UpdateInput{
				ID:        existing.ID,
				Title:     in.Title,
				Slug:      in.Slug,
				ContentMD: in.ContentMD,
				DocType:   in.DocType,
				Tags:      in.Tags,
				Actor:     docActor(rc),
			})
			if err != nil {
				return nil, upsertDocOutput{}, err
			}
			if code != 0 {
				return nil, upsertDocOutput{}, serviceCodeError(code, msg)
			}
			if existing.ParentID != parentID || existing.Sort != in.Sort {
				out, code, msg, err = mustDocService(docs).Move(ctx, docsvc.MoveInput{ID: existing.ID, ParentID: parentID, Sort: in.Sort, Actor: docActor(rc)})
				if err != nil {
					return nil, upsertDocOutput{}, err
				}
				if code != 0 {
					return nil, upsertDocOutput{}, serviceCodeError(code, msg)
				}
			}
			return nil, upsertDocOutput{Action: "updated", Doc: mapDocItem(workspace.Name, project.Name, parentName, out, true)}, nil
		}
		out, code, msg, err := mustDocService(docs).Create(ctx, docsvc.CreateInput{
			Scope:     docsvc.Scope{WorkspaceID: workspace.ID, ProjectID: project.ID},
			ParentID:  parentID,
			Title:     in.Title,
			Slug:      in.Slug,
			ContentMD: in.ContentMD,
			DocType:   in.DocType,
			Tags:      in.Tags,
			Sort:      in.Sort,
			Actor:     docActor(rc),
		})
		if err != nil {
			return nil, upsertDocOutput{}, err
		}
		if code != 0 {
			return nil, upsertDocOutput{}, serviceCodeError(code, msg)
		}
		return nil, upsertDocOutput{Action: "created", Doc: mapDocItem(workspace.Name, project.Name, parentName, out, true)}, nil
	})
}

func writeContext(ctx context.Context, req *mcpsdk.CallToolRequest, metaIn changeMetaInput, resolveRequestContext requestContextResolver) (contract.RequestContext, contract.ChangeMeta, error) {
	rc, err := resolveRequestContext(ctx, req)
	if err != nil {
		return contract.RequestContext{}, contract.ChangeMeta{}, err
	}
	meta := contract.ChangeMeta{
		Source:        contract.Source(strings.TrimSpace(metaIn.Source)),
		AgentProvider: metaIn.AgentProvider,
		ChangeReason:  metaIn.ChangeReason,
		ChangeSummary: metaIn.ChangeSummary,
	}
	if err := meta.Validate(); err != nil {
		return contract.RequestContext{}, contract.ChangeMeta{}, err
	}
	return rc, meta, nil
}

func mustService(svc *contract.Service) *contract.Service {
	if svc == nil {
		panic("contract service is not configured")
	}
	return svc
}

func mustDocService(svc *docsvc.Service) *docsvc.Service {
	if svc == nil {
		panic("doc service is not configured")
	}
	return svc
}

func docActor(rc contract.RequestContext) docsvc.Actor {
	return docsvc.Actor{
		UID:      rc.Actor.UID,
		Username: rc.Actor.Username,
		UserRole: docsvc.RoleAdmin,
	}
}

func resolveDocCenter(ctx context.Context, contracts *contract.Service, docs *docsvc.Service, rc contract.RequestContext, workspaceName string) (contract.Space, *domain.Project, error) {
	workspace, err := resolveWorkspace(ctx, contracts, rc, workspaceName)
	if err != nil {
		return contract.Space{}, nil, err
	}
	project, code, msg, err := mustDocService(docs).EnsureWorkspaceProject(ctx, workspace.ID, docActor(rc))
	if err != nil {
		return contract.Space{}, nil, err
	}
	if code != 0 {
		return contract.Space{}, nil, serviceCodeError(code, msg)
	}
	return workspace, project, nil
}

func listDocCenterItems(ctx context.Context, docs *docsvc.Service, workspace contract.Space, project *domain.Project, rc contract.RequestContext) ([]docsvc.DocItem, error) {
	items, code, msg, err := mustDocService(docs).List(ctx, docsvc.ListInput{
		Scope: docsvc.Scope{WorkspaceID: workspace.ID, ProjectID: project.ID},
		Actor: docActor(rc),
	})
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, serviceCodeError(code, msg)
	}
	return items, nil
}

func resolveDocCenterItem(ctx context.Context, contracts *contract.Service, docs *docsvc.Service, rc contract.RequestContext, workspaceName, slug, title string) (contract.Space, *domain.Project, docsvc.DocItem, error) {
	workspace, project, err := resolveDocCenter(ctx, contracts, docs, rc, workspaceName)
	if err != nil {
		return contract.Space{}, nil, docsvc.DocItem{}, err
	}
	items, err := listDocCenterItems(ctx, docs, workspace, project, rc)
	if err != nil {
		return contract.Space{}, nil, docsvc.DocItem{}, err
	}
	item, ok, err := findDocItem(items, slug, title)
	if err != nil {
		return contract.Space{}, nil, docsvc.DocItem{}, err
	}
	if !ok {
		return contract.Space{}, nil, docsvc.DocItem{}, contract.NotFound("doc not found")
	}
	return workspace, project, item, nil
}

func filterDocItems(items []docsvc.DocItem, keyword string, limit int64) []docsvc.DocItem {
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	out := make([]docsvc.DocItem, 0, len(items))
	for _, item := range items {
		if keyword == "" || docMatches(item, keyword) {
			out = append(out, item)
		}
		if limit > 0 && int64(len(out)) >= limit {
			break
		}
	}
	return out
}

func docMatches(item docsvc.DocItem, keyword string) bool {
	if strings.Contains(strings.ToLower(item.Title), keyword) || strings.Contains(strings.ToLower(item.Slug), keyword) {
		return true
	}
	for _, tag := range item.Tags {
		if strings.Contains(strings.ToLower(tag), keyword) {
			return true
		}
	}
	return false
}

func findDocItem(items []docsvc.DocItem, slug, title string) (docsvc.DocItem, bool, error) {
	slug = strings.TrimSpace(slug)
	title = strings.TrimSpace(title)
	if slug == "" && title == "" {
		return docsvc.DocItem{}, false, contract.InvalidArgument("doc slug or title is required")
	}
	var matches []docsvc.DocItem
	for _, item := range items {
		if slug != "" && item.Slug == slug {
			matches = append(matches, item)
			continue
		}
		if title != "" && item.Title == title {
			matches = append(matches, item)
		}
	}
	if len(matches) == 0 {
		return docsvc.DocItem{}, false, nil
	}
	if len(matches) > 1 {
		return docsvc.DocItem{}, false, contract.InvalidArgument("doc reference is ambiguous")
	}
	return matches[0], true, nil
}

func resolveParentDoc(items []docsvc.DocItem, slug, title string) (int64, string, error) {
	if strings.TrimSpace(slug) == "" && strings.TrimSpace(title) == "" {
		return 0, "", nil
	}
	item, ok, err := findDocItem(items, slug, title)
	if err != nil {
		return 0, "", err
	}
	if !ok {
		return 0, "", contract.NotFound("parent doc not found")
	}
	return item.ID, item.Title, nil
}

func isNormalMCPProject(project contract.Project) bool {
	kind := strings.TrimSpace(project.Kind)
	return kind == "" || kind == "api"
}

func resolveAllowedDocParent(items []docsvc.DocItem, parentTitle, parentSlug, boundProject string) (docsvc.DocItem, error) {
	parentTitle = strings.TrimSpace(parentTitle)
	parentSlug = strings.TrimSpace(parentSlug)
	boundProject = strings.TrimSpace(boundProject)
	if parentTitle == "" && parentSlug == "" {
		return docsvc.DocItem{}, contract.InvalidArgument("parent_title or parent_slug is required")
	}
	if boundProject == "" {
		return docsvc.DocItem{}, contract.InvalidArgument("bound_project is required")
	}

	var byTitle *docsvc.DocItem
	var bySlug *docsvc.DocItem
	for i := range items {
		item := items[i]
		if parentTitle != "" && item.Title == parentTitle {
			cp := item
			byTitle = &cp
		}
		if parentSlug != "" && item.Slug == parentSlug {
			cp := item
			bySlug = &cp
		}
	}
	if byTitle == nil && parentTitle != "" {
		return docsvc.DocItem{}, contract.NotFound("target doc group not found: " + parentTitle)
	}
	if bySlug == nil && parentSlug != "" {
		return docsvc.DocItem{}, contract.NotFound("target doc group slug not found: " + parentSlug)
	}
	if byTitle != nil && bySlug != nil && byTitle.ID != bySlug.ID {
		return docsvc.DocItem{}, contract.InvalidArgument("parent_title and parent_slug must resolve to the same doc group")
	}

	target := byTitle
	if target == nil {
		target = bySlug
	}
	if target == nil {
		return docsvc.DocItem{}, contract.NotFound("target doc group not found")
	}
	if target.ParentID != 0 || target.DocType != docsvc.DocTypeGroup {
		return docsvc.DocItem{}, contract.InvalidArgument("target parent must be a first-level doc group")
	}
	if !allowedDocGroupTitle(target.Title, boundProject) {
		return docsvc.DocItem{}, contract.PermissionDenied("target doc group is not allowed for bound project: " + target.Title)
	}
	return *target, nil
}

func allowedDocGroupTitle(title, boundProject string) bool {
	title = strings.TrimSpace(title)
	boundProject = strings.TrimSpace(boundProject)
	return title == docsvc.DocGroupPublicTitle || title == docsvc.DocGroupTemplatesTitle || title == boundProject
}

func parentTitle(parentID int64, items []docsvc.DocItem) string {
	if parentID <= 0 {
		return ""
	}
	for _, item := range items {
		if item.ID == parentID {
			return item.Title
		}
	}
	return ""
}

func serviceCodeError(code int64, msg string) error {
	if code == 404 {
		return contract.NotFound(msg)
	}
	if code == 400 {
		return contract.InvalidArgument(msg)
	}
	if code == 403 {
		return contract.PermissionDenied(msg)
	}
	return errors.New(msg)
}

func resolveWorkspace(ctx context.Context, svc *contract.Service, rc contract.RequestContext, name string) (contract.Space, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return contract.Space{}, contract.InvalidArgument("workspace is required")
	}
	out, err := mustService(svc).ListSpaces(ctx, rc, contract.ListSpacesInput{Keyword: name, PageInput: contract.PageInput{Limit: 100}})
	if err != nil {
		return contract.Space{}, err
	}
	var matches []contract.Space
	for _, item := range out.Items {
		if item.Name == name {
			matches = append(matches, item)
		}
	}
	if len(matches) == 0 {
		return contract.Space{}, contract.NotFound("workspace not found: " + name)
	}
	if len(matches) > 1 {
		return contract.Space{}, contract.InvalidArgument("workspace name is ambiguous: " + name)
	}
	return matches[0], nil
}

func resolveProject(ctx context.Context, svc *contract.Service, rc contract.RequestContext, workspaceName, projectName string) (resolvedProject, error) {
	projectName = strings.TrimSpace(projectName)
	if projectName == "" {
		return resolvedProject{}, contract.InvalidArgument("project is required")
	}
	workspace, err := resolveWorkspace(ctx, svc, rc, workspaceName)
	if err != nil {
		return resolvedProject{}, err
	}
	out, err := mustService(svc).ListProjects(ctx, rc, contract.ListProjectsInput{SpaceID: workspace.ID, PageInput: contract.PageInput{Limit: 100}})
	if err != nil {
		return resolvedProject{}, err
	}
	var matches []contract.Project
	for _, item := range out.Items {
		if item.SpaceID == workspace.ID && item.Name == projectName {
			matches = append(matches, item)
		}
	}
	if len(matches) == 0 {
		return resolvedProject{}, contract.NotFound("project not found in workspace " + workspaceName + ": " + projectName)
	}
	if len(matches) > 1 {
		return resolvedProject{}, contract.InvalidArgument("project name is ambiguous in workspace " + workspaceName + ": " + projectName)
	}
	return resolvedProject{Workspace: workspace, Project: matches[0]}, nil
}

func resolveCat(ctx context.Context, svc *contract.Service, rc contract.RequestContext, workspaceName, projectName, catName string) (resolvedCat, error) {
	catName = strings.TrimSpace(catName)
	if catName == "" {
		return resolvedCat{}, contract.InvalidArgument("cat is required")
	}
	project, err := resolveProject(ctx, svc, rc, workspaceName, projectName)
	if err != nil {
		return resolvedCat{}, err
	}
	out, err := mustService(svc).ListGroups(ctx, rc, contract.ListGroupsInput{ProjectID: project.Project.ID})
	if err != nil {
		return resolvedCat{}, err
	}
	var matches []contract.Group
	for _, item := range out.Items {
		if item.Name == catName {
			matches = append(matches, item)
		}
	}
	if len(matches) == 0 {
		return resolvedCat{}, contract.NotFound("cat not found in project " + projectName + ": " + catName)
	}
	if len(matches) > 1 {
		return resolvedCat{}, contract.InvalidArgument("cat name is ambiguous in project " + projectName + ": " + catName)
	}
	return resolvedCat{resolvedProject: project, Cat: matches[0]}, nil
}

func resolveProjectAndOptionalCat(ctx context.Context, svc *contract.Service, rc contract.RequestContext, workspaceName, projectName, catName string) (resolvedProject, int64, error) {
	if strings.TrimSpace(catName) == "" {
		project, err := resolveProject(ctx, svc, rc, workspaceName, projectName)
		return project, 0, err
	}
	cat, err := resolveCat(ctx, svc, rc, workspaceName, projectName, catName)
	if err != nil {
		return resolvedProject{}, 0, err
	}
	return cat.resolvedProject, cat.Cat.ID, nil
}

func resolveInterface(ctx context.Context, svc *contract.Service, rc contract.RequestContext, workspaceName, projectName, method, path string) (resolvedProject, contract.InterfaceDetail, error) {
	project, err := resolveProject(ctx, svc, rc, workspaceName, projectName)
	if err != nil {
		return resolvedProject{}, contract.InterfaceDetail{}, err
	}
	method = strings.ToUpper(strings.TrimSpace(method))
	path = strings.TrimSpace(path)
	if method == "" || path == "" {
		return resolvedProject{}, contract.InterfaceDetail{}, contract.InvalidArgument("method and path are required")
	}
	out, err := mustService(svc).SearchInterfaces(ctx, rc, contract.SearchInterfacesInput{ProjectID: project.Project.ID, Keyword: path, Limit: 100})
	if err != nil {
		return resolvedProject{}, contract.InterfaceDetail{}, err
	}
	var matches []contract.Interface
	for _, item := range out.Items {
		if item.Path == path && strings.ToUpper(item.Method) == method {
			matches = append(matches, item)
		}
	}
	if len(matches) == 0 {
		return resolvedProject{}, contract.InterfaceDetail{}, contract.NotFound("interface not found: " + method + " " + path)
	}
	if len(matches) > 1 {
		return resolvedProject{}, contract.InterfaceDetail{}, contract.InvalidArgument("interface is ambiguous: " + method + " " + path)
	}
	detail, err := mustService(svc).GetInterface(ctx, rc, contract.GetInterfaceInput{ID: matches[0].ID})
	return project, detail, err
}

func catNameMap(ctx context.Context, svc *contract.Service, rc contract.RequestContext, project resolvedProject) (map[int64]string, error) {
	out, err := mustService(svc).ListGroups(ctx, rc, contract.ListGroupsInput{ProjectID: project.Project.ID})
	if err != nil {
		return nil, err
	}
	names := make(map[int64]string, len(out.Items))
	for _, item := range out.Items {
		names[item.ID] = item.Name
	}
	return names, nil
}

func filterProjectsByKeyword(items []contract.Project, keyword string) []contract.Project {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return items
	}
	out := make([]contract.Project, 0, len(items))
	for _, item := range items {
		if strings.Contains(item.Name, keyword) {
			out = append(out, item)
		}
	}
	return out
}

func mapWorkspaces(items []contract.Space) listWorkspacesOutput {
	out := make([]workspaceOutput, 0, len(items))
	for _, item := range items {
		out = append(out, mapWorkspace(item))
	}
	return listWorkspacesOutput{Items: out}
}

func mapWorkspace(item contract.Space) workspaceOutput {
	return workspaceOutput{Workspace: item.Name, Description: item.Description, UpdatedAt: item.UpdatedAt}
}

func mapProjects(workspace contract.Space, items []contract.Project) listProjectsOutput {
	out := make([]projectOutput, 0, len(items))
	for _, item := range items {
		out = append(out, mapProject(workspace, item))
	}
	return listProjectsOutput{Items: out}
}

func mapProject(workspace contract.Space, item contract.Project) projectOutput {
	return projectOutput{Workspace: workspace.Name, Project: item.Name, BasePath: item.BasePath, Desc: item.Desc, Kind: item.Kind, UpdatedAt: item.UpdatedAt}
}

func mapCats(project resolvedProject, items []contract.Group) listCatsOutput {
	out := make([]catOutput, 0, len(items))
	for _, item := range items {
		out = append(out, mapCat(project, item))
	}
	return listCatsOutput{Items: out}
}

func mapCat(project resolvedProject, item contract.Group) catOutput {
	return catOutput{Workspace: project.Workspace.Name, Project: project.Project.Name, Cat: item.Name, Desc: item.Desc, Source: item.Source, AgentProvider: item.AgentProvider, UpdatedAt: item.UpdatedAt}
}

func mapInterfaces(project resolvedProject, catNames map[int64]string, items []contract.Interface) listInterfacesOutput {
	out := make([]interfaceOutput, 0, len(items))
	for _, item := range items {
		out = append(out, mapInterface(project, catNames, item))
	}
	return listInterfacesOutput{Items: out}
}

func mapInterface(project resolvedProject, catNames map[int64]string, item contract.Interface) interfaceOutput {
	return interfaceOutput{
		Workspace:     project.Workspace.Name,
		Project:       project.Project.Name,
		Cat:           catNames[item.GroupID],
		Title:         item.Title,
		Path:          item.Path,
		Method:        item.Method,
		Status:        item.Status,
		Source:        item.Source,
		AgentProvider: item.AgentProvider,
		UpdatedAt:     item.UpdatedAt,
	}
}

func mapInterfaceDetail(project resolvedProject, catNames map[int64]string, item contract.InterfaceDetail) interfaceDetailOutput {
	return interfaceDetailOutput{
		interfaceOutput:     mapInterface(project, catNames, item.Interface),
		Desc:                item.Desc,
		Markdown:            item.Markdown,
		ReqQuery:            item.ReqQuery,
		ReqHeaders:          item.ReqHeaders,
		ReqParams:           item.ReqParams,
		ReqBodyType:         item.ReqBodyType,
		ReqBodyIsJSONSchema: item.ReqBodyIsJSONSchema,
		ReqBodyForm:         item.ReqBodyForm,
		ReqBodyOther:        item.ReqBodyOther,
		ResBodyType:         item.ResBodyType,
		ResBody:             item.ResBody,
		ResBodyIsJSONSchema: item.ResBodyIsJSONSchema,
	}
}

func mapDocItems(workspaceName, projectName string, items []docsvc.DocItem, includeContent bool) listDocsOutput {
	parentNames := make(map[int64]string, len(items))
	for _, item := range items {
		parentNames[item.ID] = item.Title
	}
	out := make([]docOutput, 0, len(items))
	for _, item := range items {
		out = append(out, mapDocItem(workspaceName, projectName, parentNames[item.ParentID], item, includeContent))
	}
	return listDocsOutput{Items: out}
}

func mapDocItem(workspaceName, projectName, parentName string, item docsvc.DocItem, includeContent bool) docOutput {
	out := docOutput{
		Workspace: workspaceName,
		Project:   projectName,
		Title:     item.Title,
		Slug:      item.Slug,
		Parent:    parentName,
		DocType:   item.DocType,
		Tags:      item.Tags,
		Sort:      item.Sort,
		UpdatedAt: item.UpdatedAt,
	}
	if includeContent {
		out.ContentMD = item.ContentMD
	}
	return out
}

func toCreateInterfaceInput(in upsertInterfaceInput, projectID, catID int64) contract.CreateInterfaceInput {
	return contract.CreateInterfaceInput{
		ProjectID:           projectID,
		GroupID:             catID,
		Title:               in.Title,
		Path:                in.Path,
		Method:              in.Method,
		Description:         in.Description,
		Desc:                in.Desc,
		Markdown:            in.Markdown,
		Status:              in.Status,
		ReqQuery:            in.ReqQuery,
		ReqHeaders:          in.ReqHeaders,
		ReqParams:           in.ReqParams,
		ReqBodyType:         in.ReqBodyType,
		ReqBodyForm:         in.ReqBodyForm,
		ReqBodyOther:        in.ReqBodyOther,
		ReqBodyIsJSONSchema: in.ReqBodyIsJSONSchema,
		RequestSchema:       in.RequestSchema,
		RequestExample:      in.RequestExample,
		ResBodyType:         in.ResBodyType,
		ResBody:             in.ResBody,
		ResBodyIsJSONSchema: in.ResBodyIsJSONSchema,
		ResponseSchema:      in.ResponseSchema,
		ResponseExample:     in.ResponseExample,
		APIOpened:           in.APIOpened,
		Tag:                 in.Tag,
	}
}

func toBatchInterfaceInputs(items []batchInterfaceInput) []contract.BatchInterfaceInput {
	out := make([]contract.BatchInterfaceInput, 0, len(items))
	for _, item := range items {
		out = append(out, contract.BatchInterfaceInput{
			Title:           item.Title,
			Path:            item.Path,
			Method:          item.Method,
			Description:     item.Description,
			Markdown:        item.Markdown,
			Status:          item.Status,
			ReqQuery:        item.ReqQuery,
			ReqHeaders:      item.ReqHeaders,
			ReqParams:       item.ReqParams,
			ReqBodyForm:     item.ReqBodyForm,
			RequestSchema:   item.RequestSchema,
			RequestExample:  item.RequestExample,
			ResponseSchema:  item.ResponseSchema,
			ResponseExample: item.ResponseExample,
			APIOpened:       item.APIOpened,
			Tag:             item.Tag,
		})
	}
	return out
}
