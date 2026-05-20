package mcp

import (
	"context"

	"apimind/internal/contract"
	"apimind/internal/domain"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type changeMetaInput struct {
	ChangeReason  string `json:"change_reason" jsonschema:"change reason for this write"`
	ChangeSummary string `json:"change_summary" jsonschema:"short summary of this write"`
}

type emptyInput struct{}

type idInput struct {
	ID int64 `json:"id" jsonschema:"resource id"`
}

type listSpacesInput struct {
	Keyword string `json:"keyword,omitempty" jsonschema:"optional keyword"`
	Limit   int64  `json:"limit,omitempty" jsonschema:"maximum number of items"`
}

type listProjectsInput struct {
	SpaceID int64  `json:"space_id,omitempty" jsonschema:"space id"`
	Keyword string `json:"keyword,omitempty" jsonschema:"optional keyword"`
	Limit   int64  `json:"limit,omitempty" jsonschema:"maximum number of items"`
}

type listGroupsInput struct {
	ProjectID int64 `json:"project_id" jsonschema:"project id"`
}

type createGroupInput struct {
	ProjectID int64  `json:"project_id" jsonschema:"project id"`
	Name      string `json:"name" jsonschema:"group name"`
	Desc      string `json:"desc,omitempty" jsonschema:"group description"`
	changeMetaInput
}

type updateGroupInput struct {
	ID   int64  `json:"id" jsonschema:"group id"`
	Name string `json:"name,omitempty" jsonschema:"group name"`
	Desc string `json:"desc,omitempty" jsonschema:"group description"`
	changeMetaInput
}

type upsertGroupInput struct {
	ID        int64  `json:"id,omitempty" jsonschema:"optional group id"`
	ProjectID int64  `json:"project_id,omitempty" jsonschema:"project id"`
	Name      string `json:"name" jsonschema:"group name"`
	Desc      string `json:"desc,omitempty" jsonschema:"group description"`
	changeMetaInput
}

type listInterfacesInput struct {
	ProjectID int64 `json:"project_id" jsonschema:"project id"`
	GroupID   int64 `json:"group_id,omitempty" jsonschema:"optional group id"`
	Page      int64 `json:"page,omitempty" jsonschema:"page number"`
	Limit     int64 `json:"limit,omitempty" jsonschema:"page size"`
}

type searchInterfacesInput struct {
	ProjectID int64  `json:"project_id" jsonschema:"project id"`
	Keyword   string `json:"keyword" jsonschema:"keyword"`
	Limit     int64  `json:"limit,omitempty" jsonschema:"maximum number of items"`
}

type createInterfaceInput struct {
	ProjectID           int64                         `json:"project_id" jsonschema:"project id"`
	GroupID             int64                         `json:"group_id,omitempty" jsonschema:"group id"`
	Title               string                        `json:"title" jsonschema:"interface title"`
	Path                string                        `json:"path" jsonschema:"interface path"`
	Method              string                        `json:"method,omitempty" jsonschema:"HTTP method"`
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
	ResBodyType         string                        `json:"res_body_type,omitempty" jsonschema:"response body type"`
	ResBody             string                        `json:"res_body,omitempty" jsonschema:"response body or schema"`
	ResBodyIsJSONSchema bool                          `json:"res_body_is_json_schema,omitempty" jsonschema:"whether res_body is JSON schema"`
	APIOpened           bool                          `json:"api_opened,omitempty" jsonschema:"whether API is opened"`
	Tag                 []string                      `json:"tag,omitempty" jsonschema:"tags"`
	changeMetaInput
}

type updateInterfaceInput struct {
	ID int64 `json:"id" jsonschema:"interface id"`
	createInterfaceInput
}

type upsertInterfaceInput struct {
	ID int64 `json:"id,omitempty" jsonschema:"optional interface id"`
	createInterfaceInput
}

func registerTools(srv *mcpsdk.Server, contracts *contract.Service) {
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "ping", Description: "Check ApiMind MCP contract service health"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in emptyInput) (*mcpsdk.CallToolResult, contract.PingResult, error) {
		return nil, contracts.Ping(ctx), nil
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "list_spaces", Description: "List or search read-only ApiMind spaces"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in listSpacesInput) (*mcpsdk.CallToolResult, contract.ListSpacesResult, error) {
		rc, err := requestContextFromToolRequest(req)
		if err != nil {
			return nil, contract.ListSpacesResult{}, err
		}
		out, err := mustService(contracts).ListSpaces(ctx, rc, contract.ListSpacesInput{Keyword: in.Keyword, PageInput: contract.PageInput{Limit: in.Limit}})
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "get_space", Description: "Get a read-only ApiMind space"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in idInput) (*mcpsdk.CallToolResult, contract.Space, error) {
		rc, err := requestContextFromToolRequest(req)
		if err != nil {
			return nil, contract.Space{}, err
		}
		out, err := mustService(contracts).GetSpace(ctx, rc, contract.GetSpaceInput{ID: in.ID})
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "search_spaces", Description: "Search read-only ApiMind spaces"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in listSpacesInput) (*mcpsdk.CallToolResult, contract.ListSpacesResult, error) {
		rc, err := requestContextFromToolRequest(req)
		if err != nil {
			return nil, contract.ListSpacesResult{}, err
		}
		out, err := mustService(contracts).SearchSpaces(ctx, rc, contract.SearchSpacesInput{Keyword: in.Keyword, Limit: in.Limit})
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "list_projects", Description: "List or search read-only ApiMind projects"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in listProjectsInput) (*mcpsdk.CallToolResult, contract.ListProjectsResult, error) {
		rc, err := requestContextFromToolRequest(req)
		if err != nil {
			return nil, contract.ListProjectsResult{}, err
		}
		out, err := mustService(contracts).ListProjects(ctx, rc, contract.ListProjectsInput{SpaceID: in.SpaceID, Keyword: in.Keyword, PageInput: contract.PageInput{Limit: in.Limit}})
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "get_project", Description: "Get a read-only ApiMind project"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in idInput) (*mcpsdk.CallToolResult, contract.Project, error) {
		rc, err := requestContextFromToolRequest(req)
		if err != nil {
			return nil, contract.Project{}, err
		}
		out, err := mustService(contracts).GetProject(ctx, rc, contract.GetProjectInput{ID: in.ID})
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "search_projects", Description: "Search read-only ApiMind projects"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in listProjectsInput) (*mcpsdk.CallToolResult, contract.ListProjectsResult, error) {
		rc, err := requestContextFromToolRequest(req)
		if err != nil {
			return nil, contract.ListProjectsResult{}, err
		}
		out, err := mustService(contracts).SearchProjects(ctx, rc, contract.SearchProjectsInput{Keyword: in.Keyword, Limit: in.Limit})
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "list_groups", Description: "List ApiMind interface groups in a project"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in listGroupsInput) (*mcpsdk.CallToolResult, contract.ListGroupsResult, error) {
		rc, err := requestContextFromToolRequest(req)
		if err != nil {
			return nil, contract.ListGroupsResult{}, err
		}
		out, err := mustService(contracts).ListGroups(ctx, rc, contract.ListGroupsInput{ProjectID: in.ProjectID})
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "get_group", Description: "Get an ApiMind interface group"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in idInput) (*mcpsdk.CallToolResult, contract.Group, error) {
		rc, err := requestContextFromToolRequest(req)
		if err != nil {
			return nil, contract.Group{}, err
		}
		out, err := mustService(contracts).GetGroup(ctx, rc, contract.GetGroupInput{ID: in.ID})
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "create_group", Description: "Create an ApiMind interface group"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in createGroupInput) (*mcpsdk.CallToolResult, contract.Group, error) {
		rc, meta, err := writeContext(req, in.changeMetaInput)
		if err != nil {
			return nil, contract.Group{}, err
		}
		out, err := mustService(contracts).CreateGroup(ctx, rc, contract.CreateGroupInput{ProjectID: in.ProjectID, Name: in.Name, Desc: in.Desc}, meta)
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "update_group", Description: "Update an ApiMind interface group"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in updateGroupInput) (*mcpsdk.CallToolResult, contract.Group, error) {
		rc, meta, err := writeContext(req, in.changeMetaInput)
		if err != nil {
			return nil, contract.Group{}, err
		}
		out, err := mustService(contracts).UpdateGroup(ctx, rc, contract.UpdateGroupInput{ID: in.ID, Name: in.Name, Desc: in.Desc}, meta)
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "upsert_group", Description: "Create or update an ApiMind interface group by id or project/name"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in upsertGroupInput) (*mcpsdk.CallToolResult, contract.UpsertGroupResult, error) {
		rc, meta, err := writeContext(req, in.changeMetaInput)
		if err != nil {
			return nil, contract.UpsertGroupResult{}, err
		}
		out, err := mustService(contracts).UpsertGroup(ctx, rc, contract.UpsertGroupInput{ID: in.ID, ProjectID: in.ProjectID, Name: in.Name, Desc: in.Desc}, meta)
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "list_interfaces", Description: "List ApiMind interfaces by project or group"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in listInterfacesInput) (*mcpsdk.CallToolResult, contract.ListInterfacesResult, error) {
		rc, err := requestContextFromToolRequest(req)
		if err != nil {
			return nil, contract.ListInterfacesResult{}, err
		}
		out, err := mustService(contracts).ListInterfaces(ctx, rc, contract.ListInterfacesInput{ProjectID: in.ProjectID, GroupID: in.GroupID, PageInput: contract.PageInput{Page: in.Page, Limit: in.Limit}})
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "get_interface", Description: "Get an ApiMind interface detail"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in idInput) (*mcpsdk.CallToolResult, contract.InterfaceDetail, error) {
		rc, err := requestContextFromToolRequest(req)
		if err != nil {
			return nil, contract.InterfaceDetail{}, err
		}
		out, err := mustService(contracts).GetInterface(ctx, rc, contract.GetInterfaceInput{ID: in.ID})
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "search_interfaces", Description: "Search ApiMind interfaces inside one project"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in searchInterfacesInput) (*mcpsdk.CallToolResult, contract.ListInterfacesResult, error) {
		rc, err := requestContextFromToolRequest(req)
		if err != nil {
			return nil, contract.ListInterfacesResult{}, err
		}
		out, err := mustService(contracts).SearchInterfaces(ctx, rc, contract.SearchInterfacesInput{ProjectID: in.ProjectID, Keyword: in.Keyword, Limit: in.Limit})
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "create_interface", Description: "Create an ApiMind interface contract"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in createInterfaceInput) (*mcpsdk.CallToolResult, contract.InterfaceDetail, error) {
		rc, meta, err := writeContext(req, in.changeMetaInput)
		if err != nil {
			return nil, contract.InterfaceDetail{}, err
		}
		out, err := mustService(contracts).CreateInterface(ctx, rc, toCreateInterfaceInput(in), meta)
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "update_interface", Description: "Update an ApiMind interface contract"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in updateInterfaceInput) (*mcpsdk.CallToolResult, contract.InterfaceDetail, error) {
		rc, meta, err := writeContext(req, in.changeMetaInput)
		if err != nil {
			return nil, contract.InterfaceDetail{}, err
		}
		input := toUpdateInterfaceInput(in.createInterfaceInput)
		input.ID = in.ID
		out, err := mustService(contracts).UpdateInterface(ctx, rc, input, meta)
		return nil, out, err
	})
	mcpsdk.AddTool(srv, &mcpsdk.Tool{Name: "upsert_interface", Description: "Create or update an ApiMind interface by id or project/path/method"}, func(ctx context.Context, req *mcpsdk.CallToolRequest, in upsertInterfaceInput) (*mcpsdk.CallToolResult, contract.UpsertInterfaceResult, error) {
		rc, meta, err := writeContext(req, in.changeMetaInput)
		if err != nil {
			return nil, contract.UpsertInterfaceResult{}, err
		}
		out, err := mustService(contracts).UpsertInterface(ctx, rc, contract.UpsertInterfaceInput{ID: in.ID, CreateInterfaceInput: toCreateInterfaceInput(in.createInterfaceInput)}, meta)
		return nil, out, err
	})
}

func writeContext(req *mcpsdk.CallToolRequest, metaIn changeMetaInput) (contract.RequestContext, contract.ChangeMeta, error) {
	rc, err := requestContextFromToolRequest(req)
	if err != nil {
		return contract.RequestContext{}, contract.ChangeMeta{}, err
	}
	meta := contract.ChangeMeta{Source: rc.Actor.Source, ChangeReason: metaIn.ChangeReason, ChangeSummary: metaIn.ChangeSummary}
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

func toCreateInterfaceInput(in createInterfaceInput) contract.CreateInterfaceInput {
	return contract.CreateInterfaceInput{
		ProjectID:           in.ProjectID,
		GroupID:             in.GroupID,
		Title:               in.Title,
		Path:                in.Path,
		Method:              in.Method,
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
		ResBodyType:         in.ResBodyType,
		ResBody:             in.ResBody,
		ResBodyIsJSONSchema: in.ResBodyIsJSONSchema,
		APIOpened:           in.APIOpened,
		Tag:                 in.Tag,
	}
}

func toUpdateInterfaceInput(in createInterfaceInput) contract.UpdateInterfaceInput {
	reqJSON := in.ReqBodyIsJSONSchema
	resJSON := in.ResBodyIsJSONSchema
	apiOpened := in.APIOpened
	return contract.UpdateInterfaceInput{
		GroupID:             in.GroupID,
		Title:               in.Title,
		Path:                in.Path,
		Method:              in.Method,
		Desc:                in.Desc,
		Markdown:            in.Markdown,
		Status:              in.Status,
		ReqQuery:            in.ReqQuery,
		ReqHeaders:          in.ReqHeaders,
		ReqParams:           in.ReqParams,
		ReqBodyType:         in.ReqBodyType,
		ReqBodyForm:         in.ReqBodyForm,
		ReqBodyOther:        in.ReqBodyOther,
		ReqBodyIsJSONSchema: &reqJSON,
		ResBodyType:         in.ResBodyType,
		ResBody:             in.ResBody,
		ResBodyIsJSONSchema: &resJSON,
		APIOpened:           &apiOpened,
		Tag:                 in.Tag,
	}
}
