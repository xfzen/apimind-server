package contract

import (
	"context"
	"strings"
	"time"

	"apimind/internal/domain"
	ifacesvc "apimind/internal/service/interface"
	"go.mongodb.org/mongo-driver/bson"
)

type systemClock struct{}

func (systemClock) NowUnix() int64 {
	return time.Now().Unix()
}

func (s *Service) clock() Clock {
	if s.deps.Clock != nil {
		return s.deps.Clock
	}
	return systemClock{}
}

func (s *Service) Ping(ctx context.Context) PingResult {
	return PingResult{OK: true}
}

func (s *Service) rejectTemplateProjectByID(ctx context.Context, projectID int64) error {
	if projectID <= 0 || s.deps.Projects == nil {
		return nil
	}
	project, err := s.deps.Projects.Get(ctx, projectID)
	if err != nil {
		return err
	}
	return rejectTemplateProject(project)
}

func rejectTemplateProject(project *domain.Project) error {
	if project != nil && strings.TrimSpace(project.Kind) == "template" {
		return PermissionDenied("template project must be modified through template tools")
	}
	return nil
}

func (s *Service) ListSpaces(ctx context.Context, rc RequestContext, in ListSpacesInput) (ListSpacesResult, error) {
	if s.deps.Groups == nil {
		return ListSpacesResult{}, InvalidArgument("group store is required")
	}
	var groups []domain.Group
	var err error
	if strings.TrimSpace(in.Keyword) != "" {
		groups, err = s.deps.Groups.Search(ctx, in.Keyword, in.Limit)
	} else {
		groups, err = s.deps.Groups.ListPublic(ctx)
	}
	if err != nil {
		return ListSpacesResult{}, err
	}
	items := make([]Space, 0, len(groups))
	for _, group := range groups {
		items = append(items, mapSpace(group))
	}
	return ListSpacesResult{Items: items}, nil
}

func (s *Service) GetSpace(ctx context.Context, rc RequestContext, in GetSpaceInput) (Space, error) {
	if in.ID <= 0 {
		return Space{}, InvalidArgument("space id is required")
	}
	group, err := s.deps.Groups.Get(ctx, in.ID)
	if err != nil {
		return Space{}, err
	}
	if group == nil {
		return Space{}, NotFound("space not found")
	}
	return mapSpace(*group), nil
}

func (s *Service) SearchSpaces(ctx context.Context, rc RequestContext, in SearchSpacesInput) (ListSpacesResult, error) {
	return s.ListSpaces(ctx, rc, ListSpacesInput{Keyword: in.Keyword, PageInput: PageInput{Limit: in.Limit}})
}

func (s *Service) ListProjects(ctx context.Context, rc RequestContext, in ListProjectsInput) (ListProjectsResult, error) {
	if s.deps.Projects == nil {
		return ListProjectsResult{}, InvalidArgument("project store is required")
	}
	var projects []domain.Project
	var err error
	if strings.TrimSpace(in.Keyword) != "" {
		projects, err = s.deps.Projects.Search(ctx, in.Keyword, in.Limit)
	} else if in.SpaceID > 0 {
		projects, err = s.deps.Projects.ListByGroupWithPaging(ctx, in.SpaceID, in.Page, in.Limit)
	} else {
		return ListProjectsResult{}, InvalidArgument("space_id or keyword is required")
	}
	if err != nil {
		return ListProjectsResult{}, err
	}
	items := make([]Project, 0, len(projects))
	for _, project := range projects {
		items = append(items, mapProject(project))
	}
	return ListProjectsResult{Items: items}, nil
}

func (s *Service) GetProject(ctx context.Context, rc RequestContext, in GetProjectInput) (Project, error) {
	if err := rc.Scope.RequireProject(in.ID); err != nil {
		return Project{}, err
	}
	project, err := s.deps.Projects.Get(ctx, in.ID)
	if err != nil {
		return Project{}, err
	}
	if project == nil {
		return Project{}, NotFound("project not found")
	}
	return mapProject(*project), nil
}

func (s *Service) SearchProjects(ctx context.Context, rc RequestContext, in SearchProjectsInput) (ListProjectsResult, error) {
	return s.ListProjects(ctx, rc, ListProjectsInput{Keyword: in.Keyword, PageInput: PageInput{Limit: in.Limit}})
}

func (s *Service) ListGroups(ctx context.Context, rc RequestContext, in ListGroupsInput) (ListGroupsResult, error) {
	if err := rc.Scope.RequireProject(in.ProjectID); err != nil {
		return ListGroupsResult{}, err
	}
	cats, err := s.deps.Categories.ListByProject(ctx, in.ProjectID)
	if err != nil {
		return ListGroupsResult{}, err
	}
	items := make([]Group, 0, len(cats))
	for _, cat := range cats {
		items = append(items, mapGroup(cat))
	}
	return ListGroupsResult{Items: items}, nil
}

func (s *Service) GetGroup(ctx context.Context, rc RequestContext, in GetGroupInput) (Group, error) {
	if in.ID <= 0 {
		return Group{}, InvalidArgument("group id is required")
	}
	cat, err := s.deps.Categories.Get(ctx, in.ID)
	if err != nil {
		return Group{}, err
	}
	if cat == nil {
		return Group{}, NotFound("group not found")
	}
	if err := rc.Scope.RequireProject(cat.ProjectID); err != nil {
		return Group{}, err
	}
	return mapGroup(*cat), nil
}

func (s *Service) CreateGroup(ctx context.Context, rc RequestContext, in CreateGroupInput, meta ChangeMeta) (Group, error) {
	projectID := in.ProjectID
	if err := rc.Scope.RequireProject(projectID); err != nil {
		return Group{}, err
	}
	if err := s.rejectTemplateProjectByID(ctx, projectID); err != nil {
		return Group{}, err
	}
	if err := meta.Validate(); err != nil {
		return Group{}, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return Group{}, InvalidArgument("name is required")
	}
	now := s.clock().NowUnix()
	cat := &domain.InterfaceCategory{
		Name:              name,
		UID:               rc.Actor.UID,
		ProjectID:         projectID,
		Desc:              in.Desc,
		AddTime:           now,
		UpTime:            now,
		Source:            string(meta.Source),
		AgentProvider:     strings.TrimSpace(meta.AgentProvider),
		LastChangeReason:  strings.TrimSpace(meta.ChangeReason),
		LastChangeSummary: strings.TrimSpace(meta.ChangeSummary),
		LastChangedBy:     rc.Actor.UID,
	}
	if err := s.deps.Categories.Create(ctx, cat); err != nil {
		return Group{}, err
	}
	if err := s.writeAudit(ctx, rc, meta, "create", "interface_category", cat.ID, projectID, nil, cat); err != nil {
		return Group{}, err
	}
	return mapGroup(*cat), nil
}

func (s *Service) UpdateGroup(ctx context.Context, rc RequestContext, in UpdateGroupInput, meta ChangeMeta) (Group, error) {
	if err := meta.Validate(); err != nil {
		return Group{}, err
	}
	current, err := s.deps.Categories.Get(ctx, in.ID)
	if err != nil {
		return Group{}, err
	}
	if current == nil {
		return Group{}, NotFound("group not found")
	}
	if err := rc.Scope.RequireProject(current.ProjectID); err != nil {
		return Group{}, err
	}
	if err := s.rejectTemplateProjectByID(ctx, current.ProjectID); err != nil {
		return Group{}, err
	}
	updates := bson.M{
		"source":              string(meta.Source),
		"agent_provider":      strings.TrimSpace(meta.AgentProvider),
		"last_change_reason":  strings.TrimSpace(meta.ChangeReason),
		"last_change_summary": strings.TrimSpace(meta.ChangeSummary),
		"last_changed_by":     rc.Actor.UID,
	}
	if strings.TrimSpace(in.Name) != "" {
		updates["name"] = strings.TrimSpace(in.Name)
	}
	if in.Desc != "" {
		updates["desc"] = in.Desc
	}
	if err := s.deps.Categories.Update(ctx, in.ID, updates); err != nil {
		return Group{}, err
	}
	updated := *current
	if v, ok := updates["name"].(string); ok {
		updated.Name = v
	}
	if v, ok := updates["desc"].(string); ok {
		updated.Desc = v
	}
	updated.Source = string(meta.Source)
	updated.AgentProvider = strings.TrimSpace(meta.AgentProvider)
	updated.LastChangeReason = strings.TrimSpace(meta.ChangeReason)
	updated.LastChangeSummary = strings.TrimSpace(meta.ChangeSummary)
	updated.LastChangedBy = rc.Actor.UID
	if err := s.writeAudit(ctx, rc, meta, "update", "interface_category", updated.ID, updated.ProjectID, current, updated); err != nil {
		return Group{}, err
	}
	return mapGroup(updated), nil
}

func (s *Service) UpsertGroup(ctx context.Context, rc RequestContext, in UpsertGroupInput, meta ChangeMeta) (UpsertGroupResult, error) {
	if in.ID > 0 {
		group, err := s.UpdateGroup(ctx, rc, UpdateGroupInput{ID: in.ID, Name: in.Name, Desc: in.Desc}, meta)
		return UpsertGroupResult{Action: "update", Group: group}, err
	}
	if err := rc.Scope.RequireProject(in.ProjectID); err != nil {
		return UpsertGroupResult{}, err
	}
	if err := s.rejectTemplateProjectByID(ctx, in.ProjectID); err != nil {
		return UpsertGroupResult{}, err
	}
	if strings.TrimSpace(in.Name) != "" {
		existing, err := s.deps.Categories.FindByProjectAndName(ctx, in.ProjectID, in.Name)
		if err != nil {
			return UpsertGroupResult{}, err
		}
		if existing != nil {
			group, err := s.UpdateGroup(ctx, rc, UpdateGroupInput{ID: existing.ID, Name: in.Name, Desc: in.Desc}, meta)
			return UpsertGroupResult{Action: "update", Group: group}, err
		}
	}
	group, err := s.CreateGroup(ctx, rc, CreateGroupInput{ProjectID: in.ProjectID, Name: in.Name, Desc: in.Desc}, meta)
	return UpsertGroupResult{Action: "create", Group: group}, err
}

func (s *Service) ListInterfaces(ctx context.Context, rc RequestContext, in ListInterfacesInput) (ListInterfacesResult, error) {
	if err := rc.Scope.RequireProject(in.ProjectID); err != nil {
		return ListInterfacesResult{}, err
	}
	var items []domain.Interface
	var err error
	if in.GroupID > 0 {
		items, err = s.deps.Interfaces.ListByCategoryWithPage(ctx, in.GroupID, in.Page, in.Limit)
	} else {
		items, err = s.deps.Interfaces.ListByProjectWithPage(ctx, in.ProjectID, in.Page, in.Limit)
	}
	if err != nil {
		return ListInterfacesResult{}, err
	}
	out := make([]Interface, 0, len(items))
	for _, item := range items {
		out = append(out, mapInterface(item))
	}
	return ListInterfacesResult{Items: out}, nil
}

func (s *Service) GetInterface(ctx context.Context, rc RequestContext, in GetInterfaceInput) (InterfaceDetail, error) {
	if in.ID <= 0 {
		return InterfaceDetail{}, InvalidArgument("interface id is required")
	}
	iface, err := s.deps.Interfaces.Get(ctx, in.ID)
	if err != nil {
		return InterfaceDetail{}, err
	}
	if iface == nil {
		return InterfaceDetail{}, NotFound("interface not found")
	}
	if err := rc.Scope.RequireProject(iface.ProjectID); err != nil {
		return InterfaceDetail{}, err
	}
	return mapInterfaceDetail(*iface), nil
}

func (s *Service) SearchInterfaces(ctx context.Context, rc RequestContext, in SearchInterfacesInput) (ListInterfacesResult, error) {
	if err := rc.Scope.RequireProject(in.ProjectID); err != nil {
		return ListInterfacesResult{}, err
	}
	items, err := s.deps.Interfaces.SearchByProject(ctx, in.ProjectID, in.Keyword, in.Limit)
	if err != nil {
		return ListInterfacesResult{}, err
	}
	out := make([]Interface, 0, len(items))
	for _, item := range items {
		out = append(out, mapInterface(item))
	}
	return ListInterfacesResult{Items: out}, nil
}

func (s *Service) CreateInterface(ctx context.Context, rc RequestContext, in CreateInterfaceInput, meta ChangeMeta) (InterfaceDetail, error) {
	if err := rc.Scope.RequireProject(in.ProjectID); err != nil {
		return InterfaceDetail{}, err
	}
	if err := s.rejectTemplateProjectByID(ctx, in.ProjectID); err != nil {
		return InterfaceDetail{}, err
	}
	if err := meta.Validate(); err != nil {
		return InterfaceDetail{}, err
	}
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Path) == "" {
		return InterfaceDetail{}, InvalidArgument("title and path are required")
	}
	groupID, err := s.ensureGroupID(ctx, rc, in.ProjectID, in.GroupID, meta)
	if err != nil {
		return InterfaceDetail{}, err
	}
	method := strings.ToUpper(strings.TrimSpace(in.Method))
	if method == "" {
		method = "GET"
	}
	if s.deps.InterfaceService != nil {
		iface, code, msg, err := s.deps.InterfaceService.Add(ctx, ifacesvc.AddInput{
			ProjectID:           in.ProjectID,
			Title:               in.Title,
			Path:                in.Path,
			Method:              method,
			CatID:               groupID,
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
			CustomFieldValue:    in.CustomFieldValue,
			APIOpened:           in.APIOpened,
			Tag:                 in.Tag,
		})
		if err != nil {
			return InterfaceDetail{}, err
		}
		if code != 0 {
			return InterfaceDetail{}, InvalidArgument(msg)
		}
		updates := changeMetaUpdates(rc, meta)
		updates["uid"] = rc.Actor.UID
		updates["catid"] = groupID
		if err := s.deps.Interfaces.Update(ctx, iface.ID, updates); err != nil {
			return InterfaceDetail{}, err
		}
		iface.UID = rc.Actor.UID
		iface.CatID = groupID
		applyInterfaceMeta(iface, rc, meta)
		if err := s.writeAudit(ctx, rc, meta, "create", "interface", iface.ID, iface.ProjectID, nil, iface); err != nil {
			return InterfaceDetail{}, err
		}
		return mapInterfaceDetail(*iface), nil
	}
	now := s.clock().NowUnix()
	status := in.Status
	if status == "" {
		status = "undone"
	}
	iface := &domain.Interface{
		Title:               strings.TrimSpace(in.Title),
		UID:                 rc.Actor.UID,
		Path:                strings.TrimSpace(in.Path),
		Method:              method,
		ProjectID:           in.ProjectID,
		CatID:               groupID,
		Desc:                in.Desc,
		Markdown:            in.Markdown,
		Status:              status,
		AddTime:             now,
		UpTime:              now,
		ReqQuery:            in.ReqQuery,
		ReqHeaders:          in.ReqHeaders,
		ReqParams:           in.ReqParams,
		ReqBodyType:         in.ReqBodyType,
		ReqBodyIsJSONSchema: in.ReqBodyIsJSONSchema,
		ReqBodyForm:         in.ReqBodyForm,
		ReqBodyOther:        in.ReqBodyOther,
		ResBodyType:         in.ResBodyType,
		ResBody:             in.ResBody,
		ResBodyIsJSONSchema: in.ResBodyIsJSONSchema,
		CustomFieldValue:    in.CustomFieldValue,
		APIOpened:           in.APIOpened,
		Tag:                 in.Tag,
	}
	applyInterfaceMeta(iface, rc, meta)
	if err := s.deps.Interfaces.Create(ctx, iface); err != nil {
		return InterfaceDetail{}, err
	}
	if err := s.writeAudit(ctx, rc, meta, "create", "interface", iface.ID, iface.ProjectID, nil, iface); err != nil {
		return InterfaceDetail{}, err
	}
	return mapInterfaceDetail(*iface), nil
}

func (s *Service) UpdateInterface(ctx context.Context, rc RequestContext, in UpdateInterfaceInput, meta ChangeMeta) (InterfaceDetail, error) {
	if err := meta.Validate(); err != nil {
		return InterfaceDetail{}, err
	}
	current, err := s.deps.Interfaces.Get(ctx, in.ID)
	if err != nil {
		return InterfaceDetail{}, err
	}
	if current == nil {
		return InterfaceDetail{}, NotFound("interface not found")
	}
	if err := rc.Scope.RequireProject(current.ProjectID); err != nil {
		return InterfaceDetail{}, err
	}
	if err := s.rejectTemplateProjectByID(ctx, current.ProjectID); err != nil {
		return InterfaceDetail{}, err
	}
	updates := changeMetaUpdates(rc, meta)
	updates["edit_uid"] = rc.Actor.UID
	if in.Fields != nil {
		for key, value := range in.Fields {
			updates[key] = value
		}
	} else {
		if strings.TrimSpace(in.Title) != "" {
			updates["title"] = strings.TrimSpace(in.Title)
		}
		if strings.TrimSpace(in.Path) != "" {
			updates["path"] = strings.TrimSpace(in.Path)
		}
		if strings.TrimSpace(in.Method) != "" {
			updates["method"] = strings.ToUpper(strings.TrimSpace(in.Method))
		}
		if in.GroupID > 0 {
			updates["catid"] = in.GroupID
		}
		if in.Desc != "" {
			updates["desc"] = in.Desc
		}
		if in.Markdown != "" {
			updates["markdown"] = in.Markdown
		}
		if in.Status != "" {
			updates["status"] = in.Status
		}
		if in.ReqQuery != nil {
			updates["req_query"] = in.ReqQuery
		}
		if in.ReqHeaders != nil {
			updates["req_headers"] = in.ReqHeaders
		}
		if in.ReqParams != nil {
			updates["req_params"] = in.ReqParams
		}
		if in.ReqBodyType != "" {
			updates["req_body_type"] = in.ReqBodyType
		}
		if in.ReqBodyForm != nil {
			updates["req_body_form"] = in.ReqBodyForm
		}
		if in.ReqBodyOther != "" {
			updates["req_body_other"] = in.ReqBodyOther
		}
		if in.ReqBodyIsJSONSchema != nil {
			updates["req_body_is_json_schema"] = *in.ReqBodyIsJSONSchema
		}
		if in.ResBodyType != "" {
			updates["res_body_type"] = in.ResBodyType
		}
		if in.ResBody != "" {
			updates["res_body"] = in.ResBody
		}
		if in.ResBodyIsJSONSchema != nil {
			updates["res_body_is_json_schema"] = *in.ResBodyIsJSONSchema
		}
		if in.CustomFieldValue != "" {
			updates["custom_field_value"] = in.CustomFieldValue
		}
		if in.APIOpened != nil {
			updates["api_opened"] = *in.APIOpened
		}
		if in.Tag != nil {
			updates["tag"] = in.Tag
		}
	}
	if s.deps.InterfaceService != nil {
		code, msg, err := s.deps.InterfaceService.Update(ctx, ifacesvc.UpdateInput{ID: in.ID, Fields: updates})
		if err != nil {
			return InterfaceDetail{}, err
		}
		if code != 0 {
			return InterfaceDetail{}, InvalidArgument(msg)
		}
	} else if err := s.deps.Interfaces.Update(ctx, in.ID, updates); err != nil {
		return InterfaceDetail{}, err
	}
	updated := applyInterfaceUpdates(*current, updates)
	if err := s.writeAudit(ctx, rc, meta, "update", "interface", updated.ID, updated.ProjectID, current, updated); err != nil {
		return InterfaceDetail{}, err
	}
	return mapInterfaceDetail(updated), nil
}

type preparedInterfaceSchemas struct {
	RequestStatus   SchemaStatus
	ResponseStatus  SchemaStatus
	RequestPresent  bool
	ResponsePresent bool
	Warning         string
}

func prepareInterfaceSchemas(in *CreateInterfaceInput) (preparedInterfaceSchemas, error) {
	var out preparedInterfaceSchemas
	if strings.TrimSpace(in.Description) != "" {
		in.Desc = in.Description
	}
	req, err := normalizeSchemaInput(schemaInput{Schema: in.RequestSchema, Example: in.RequestExample})
	if err != nil {
		return out, err
	}
	if req.SchemaJSON != "" {
		in.ReqBodyType = "json"
		in.ReqBodyOther = req.SchemaJSON
		in.ReqBodyIsJSONSchema = true
		out.RequestStatus = req.Status
		out.RequestPresent = true
		out.Warning = joinWarnings(out.Warning, req.Warning)
	}
	res, err := normalizeSchemaInput(schemaInput{Schema: in.ResponseSchema, Example: in.ResponseExample})
	if err != nil {
		return out, err
	}
	if res.SchemaJSON != "" {
		in.ResBodyType = "json"
		in.ResBody = res.SchemaJSON
		in.ResBodyIsJSONSchema = true
		out.ResponseStatus = res.Status
		out.ResponsePresent = true
		out.Warning = joinWarnings(out.Warning, res.Warning)
	}
	return out, nil
}

func joinWarnings(current, next string) string {
	next = strings.TrimSpace(next)
	if next == "" {
		return current
	}
	if current == "" {
		return next
	}
	return current + "; " + next
}

func interfaceSchemaFlagPointer(present bool, value bool) *bool {
	if !present {
		return nil
	}
	return &value
}

func (s *Service) UpsertInterface(ctx context.Context, rc RequestContext, in UpsertInterfaceInput, meta ChangeMeta) (UpsertInterfaceResult, error) {
	preparedInput := in
	schemaInfo, err := prepareInterfaceSchemas(&preparedInput.CreateInterfaceInput)
	if err != nil {
		return UpsertInterfaceResult{}, err
	}
	in = preparedInput
	reqSchemaFlag := interfaceSchemaFlagPointer(schemaInfo.RequestPresent || in.ReqBodyOther != "" || in.ReqBodyType != "" || in.ReqBodyIsJSONSchema, in.ReqBodyIsJSONSchema)
	resSchemaFlag := interfaceSchemaFlagPointer(schemaInfo.ResponsePresent || in.ResBody != "" || in.ResBodyType != "" || in.ResBodyIsJSONSchema, in.ResBodyIsJSONSchema)

	if in.ID > 0 {
		detail, err := s.UpdateInterface(ctx, rc, UpdateInterfaceInput{
			ID:                  in.ID,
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
			ReqBodyIsJSONSchema: reqSchemaFlag,
			ResBodyType:         in.ResBodyType,
			ResBody:             in.ResBody,
			ResBodyIsJSONSchema: resSchemaFlag,
			CustomFieldValue:    in.CustomFieldValue,
			APIOpened:           &in.APIOpened,
			Tag:                 in.Tag,
		}, meta)
		return UpsertInterfaceResult{Action: "update", Interface: detail, RequestSchemaStatus: schemaInfo.RequestStatus, ResponseSchemaStatus: schemaInfo.ResponseStatus, Warning: schemaInfo.Warning}, err
	}
	method := strings.ToUpper(strings.TrimSpace(in.Method))
	if method == "" {
		method = "GET"
	}
	if err := rc.Scope.RequireProject(in.ProjectID); err != nil {
		return UpsertInterfaceResult{}, err
	}
	if err := s.rejectTemplateProjectByID(ctx, in.ProjectID); err != nil {
		return UpsertInterfaceResult{}, err
	}
	existing, err := s.deps.Interfaces.FindByPath(ctx, in.ProjectID, strings.TrimSpace(in.Path), method, bson.M{"_id": 1})
	if err != nil {
		return UpsertInterfaceResult{}, err
	}
	if len(existing) > 0 {
		detail, err := s.UpdateInterface(ctx, rc, UpdateInterfaceInput{
			ID:                  existing[0].ID,
			GroupID:             in.GroupID,
			Title:               in.Title,
			Path:                in.Path,
			Method:              method,
			Desc:                in.Desc,
			Markdown:            in.Markdown,
			Status:              in.Status,
			ReqQuery:            in.ReqQuery,
			ReqHeaders:          in.ReqHeaders,
			ReqParams:           in.ReqParams,
			ReqBodyType:         in.ReqBodyType,
			ReqBodyForm:         in.ReqBodyForm,
			ReqBodyOther:        in.ReqBodyOther,
			ReqBodyIsJSONSchema: reqSchemaFlag,
			ResBodyType:         in.ResBodyType,
			ResBody:             in.ResBody,
			ResBodyIsJSONSchema: resSchemaFlag,
			CustomFieldValue:    in.CustomFieldValue,
			APIOpened:           &in.APIOpened,
			Tag:                 in.Tag,
		}, meta)
		return UpsertInterfaceResult{Action: "update", Interface: detail, RequestSchemaStatus: schemaInfo.RequestStatus, ResponseSchemaStatus: schemaInfo.ResponseStatus, Warning: schemaInfo.Warning}, err
	}
	detail, err := s.CreateInterface(ctx, rc, in.CreateInterfaceInput, meta)
	return UpsertInterfaceResult{Action: "create", Interface: detail, RequestSchemaStatus: schemaInfo.RequestStatus, ResponseSchemaStatus: schemaInfo.ResponseStatus, Warning: schemaInfo.Warning}, err
}

func (s *Service) UpsertInterfacesBatch(ctx context.Context, rc RequestContext, in UpsertInterfacesBatchInput, meta ChangeMeta) (UpsertInterfacesBatchResult, error) {
	if err := rc.Scope.RequireProject(in.ProjectID); err != nil {
		return UpsertInterfacesBatchResult{}, err
	}
	if err := s.rejectTemplateProjectByID(ctx, in.ProjectID); err != nil {
		return UpsertInterfacesBatchResult{}, err
	}
	if err := meta.Validate(); err != nil {
		return UpsertInterfacesBatchResult{}, err
	}
	catNames, err := s.categoryNameMap(ctx, in.ProjectID)
	if err != nil {
		return UpsertInterfacesBatchResult{}, err
	}
	existing, err := s.listAllProjectInterfaces(ctx, in.ProjectID)
	if err != nil {
		return UpsertInterfacesBatchResult{}, err
	}
	index := make(map[string]domain.Interface, len(existing))
	for _, item := range existing {
		index[interfaceBatchKey(item.Method, item.Path)] = item
	}

	var result UpsertInterfacesBatchResult
	for _, item := range in.Items {
		itemResult := UpsertInterfacesBatchItemResult{
			Title:  item.Title,
			Method: normalizeInterfaceMethod(item.Method),
			Path:   normalizeInterfacePath(item.Path),
		}
		createInput := CreateInterfaceInput{
			ProjectID:       in.ProjectID,
			GroupID:         in.GroupID,
			Title:           item.Title,
			Path:            itemResult.Path,
			Method:          itemResult.Method,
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
		}
		key := interfaceBatchKey(createInput.Method, createInput.Path)
		if current, ok := index[key]; ok {
			got, err := s.UpsertInterface(ctx, rc, UpsertInterfaceInput{
				ID:                   current.ID,
				CreateInterfaceInput: createInput,
			}, meta)
			if err != nil {
				itemResult.Operation = "failed"
				itemResult.Error = err.Error()
				result.Failed++
			} else {
				itemResult.Operation = "updated"
				itemResult.InterfaceID = got.Interface.ID
				itemResult.RequestSchemaStatus = got.RequestSchemaStatus
				itemResult.ResponseSchemaStatus = got.ResponseSchemaStatus
				itemResult.Warning = got.Warning
				if current.CatID != in.GroupID {
					itemResult.CatMoved = true
					itemResult.PreviousCat = catNames[current.CatID]
				}
				result.Updated++
				index[key] = domain.Interface{ID: got.Interface.ID, ProjectID: got.Interface.ProjectID, CatID: got.Interface.GroupID, Path: got.Interface.Path, Method: got.Interface.Method, Title: got.Interface.Title}
			}
		} else {
			got, err := s.UpsertInterface(ctx, rc, UpsertInterfaceInput{CreateInterfaceInput: createInput}, meta)
			if err != nil {
				itemResult.Operation = "failed"
				itemResult.Error = err.Error()
				result.Failed++
			} else {
				itemResult.Operation = "created"
				itemResult.InterfaceID = got.Interface.ID
				itemResult.RequestSchemaStatus = got.RequestSchemaStatus
				itemResult.ResponseSchemaStatus = got.ResponseSchemaStatus
				itemResult.Warning = got.Warning
				result.Created++
				index[key] = domain.Interface{ID: got.Interface.ID, ProjectID: got.Interface.ProjectID, CatID: got.Interface.GroupID, Path: got.Interface.Path, Method: got.Interface.Method, Title: got.Interface.Title}
			}
		}
		result.Items = append(result.Items, itemResult)
	}
	return result, nil
}

func normalizeInterfaceMethod(method string) string {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		return "GET"
	}
	return method
}

func normalizeInterfacePath(path string) string {
	path = strings.TrimSpace(path)
	for len(path) > 1 && strings.HasSuffix(path, "/") {
		path = strings.TrimSuffix(path, "/")
	}
	return path
}

func interfaceBatchKey(method, path string) string {
	return normalizeInterfaceMethod(method) + " " + normalizeInterfacePath(path)
}

func (s *Service) listAllProjectInterfaces(ctx context.Context, projectID int64) ([]domain.Interface, error) {
	const pageSize int64 = 500
	var out []domain.Interface
	for page := int64(1); ; page++ {
		items, err := s.deps.Interfaces.ListByProjectWithPage(ctx, projectID, page, pageSize)
		if err != nil {
			return nil, err
		}
		out = append(out, items...)
		if int64(len(items)) < pageSize {
			break
		}
	}
	return out, nil
}

func (s *Service) categoryNameMap(ctx context.Context, projectID int64) (map[int64]string, error) {
	cats, err := s.deps.Categories.ListByProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]string, len(cats))
	for _, cat := range cats {
		out[cat.ID] = cat.Name
	}
	return out, nil
}

func (s *Service) ensureGroupID(ctx context.Context, rc RequestContext, projectID, groupID int64, meta ChangeMeta) (int64, error) {
	if groupID > 0 {
		return groupID, nil
	}
	cats, err := s.deps.Categories.ListByProject(ctx, projectID)
	if err != nil {
		return 0, err
	}
	if len(cats) > 0 {
		return cats[0].ID, nil
	}
	group, err := s.CreateGroup(ctx, rc, CreateGroupInput{ProjectID: projectID, Name: "公共分类", Desc: "公共分类"}, meta)
	if err != nil {
		return 0, err
	}
	return group.ID, nil
}

func (s *Service) writeAudit(ctx context.Context, rc RequestContext, meta ChangeMeta, action, resourceType string, resourceID, projectID int64, before, after interface{}) error {
	if s.deps.Logs == nil {
		return nil
	}
	return s.deps.Logs.Create(ctx, &domain.Log{
		UID:      rc.Actor.UID,
		Username: rc.Actor.Username,
		Type:     "project",
		TypeID:   projectID,
		Content:  strings.TrimSpace(meta.ChangeSummary),
		Data: bson.M{
			"source":         string(meta.Source),
			"agent_provider": strings.TrimSpace(meta.AgentProvider),
			"change_reason":  strings.TrimSpace(meta.ChangeReason),
			"change_summary": strings.TrimSpace(meta.ChangeSummary),
			"action":         action,
			"resource_type":  resourceType,
			"resource_id":    resourceID,
			"project_id":     projectID,
			"before":         before,
			"after":          after,
		},
	})
}

func changeMetaUpdates(rc RequestContext, meta ChangeMeta) bson.M {
	return bson.M{
		"source":              string(meta.Source),
		"agent_provider":      strings.TrimSpace(meta.AgentProvider),
		"last_change_reason":  strings.TrimSpace(meta.ChangeReason),
		"last_change_summary": strings.TrimSpace(meta.ChangeSummary),
		"last_changed_by":     rc.Actor.UID,
	}
}

func applyInterfaceMeta(iface *domain.Interface, rc RequestContext, meta ChangeMeta) {
	iface.Source = string(meta.Source)
	iface.AgentProvider = strings.TrimSpace(meta.AgentProvider)
	iface.LastChangeReason = strings.TrimSpace(meta.ChangeReason)
	iface.LastChangeSummary = strings.TrimSpace(meta.ChangeSummary)
	iface.LastChangedBy = rc.Actor.UID
}

func applyInterfaceUpdates(iface domain.Interface, updates bson.M) domain.Interface {
	if v, ok := updates["title"].(string); ok {
		iface.Title = v
	}
	if v, ok := updates["path"].(string); ok {
		iface.Path = v
	}
	if v, ok := updates["method"].(string); ok {
		iface.Method = v
	}
	if v, ok := updates["catid"].(int64); ok {
		iface.CatID = v
	}
	if v, ok := updates["edit_uid"].(int64); ok {
		iface.EditUID = v
	}
	if v, ok := updates["status"].(string); ok {
		iface.Status = v
	}
	if v, ok := updates["desc"].(string); ok {
		iface.Desc = v
	}
	if v, ok := updates["markdown"].(string); ok {
		iface.Markdown = v
	}
	if v, ok := updates["req_body_type"].(string); ok {
		iface.ReqBodyType = v
	}
	if v, ok := updates["req_body_other"].(string); ok {
		iface.ReqBodyOther = v
	}
	if v, ok := updates["req_body_is_json_schema"].(bool); ok {
		iface.ReqBodyIsJSONSchema = v
	}
	if v, ok := updates["res_body_type"].(string); ok {
		iface.ResBodyType = v
	}
	if v, ok := updates["res_body"].(string); ok {
		iface.ResBody = v
	}
	if v, ok := updates["res_body_is_json_schema"].(bool); ok {
		iface.ResBodyIsJSONSchema = v
	}
	if v, ok := updates["source"].(string); ok {
		iface.Source = v
	}
	if v, ok := updates["agent_provider"].(string); ok {
		iface.AgentProvider = v
	}
	if v, ok := updates["last_change_reason"].(string); ok {
		iface.LastChangeReason = v
	}
	if v, ok := updates["last_change_summary"].(string); ok {
		iface.LastChangeSummary = v
	}
	if v, ok := updates["last_changed_by"].(int64); ok {
		iface.LastChangedBy = v
	}
	return iface
}

func mapSpace(group domain.Group) Space {
	return Space{ID: group.ID, Name: group.Name, Description: group.Description, UpdatedAt: group.UpTime}
}

func mapProject(project domain.Project) Project {
	return Project{ID: project.ID, SpaceID: project.GroupID, Name: project.Name, BasePath: project.BasePath, Desc: project.Desc, Kind: strings.TrimSpace(project.Kind), UpdatedAt: project.UpTime}
}

func mapGroup(cat domain.InterfaceCategory) Group {
	return Group{ID: cat.ID, ProjectID: cat.ProjectID, Name: cat.Name, Desc: cat.Desc, Source: cat.Source, AgentProvider: cat.AgentProvider, UpdatedAt: cat.UpTime}
}

func mapInterface(iface domain.Interface) Interface {
	return Interface{ID: iface.ID, ProjectID: iface.ProjectID, GroupID: iface.CatID, Title: iface.Title, Path: iface.Path, Method: iface.Method, Status: iface.Status, Source: iface.Source, AgentProvider: iface.AgentProvider, UpdatedAt: iface.UpTime}
}

func mapInterfaceDetail(iface domain.Interface) InterfaceDetail {
	return InterfaceDetail{
		Interface:           mapInterface(iface),
		Desc:                iface.Desc,
		Markdown:            iface.Markdown,
		ReqQuery:            iface.ReqQuery,
		ReqHeaders:          iface.ReqHeaders,
		ReqParams:           iface.ReqParams,
		ReqBodyType:         iface.ReqBodyType,
		ReqBodyIsJSONSchema: iface.ReqBodyIsJSONSchema,
		ReqBodyForm:         iface.ReqBodyForm,
		ReqBodyOther:        iface.ReqBodyOther,
		ResBodyType:         iface.ResBodyType,
		ResBody:             iface.ResBody,
		ResBodyIsJSONSchema: iface.ResBodyIsJSONSchema,
	}
}
