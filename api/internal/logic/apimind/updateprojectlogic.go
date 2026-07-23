package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	projectsvc "apimind/internal/service/project"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateProjectLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新项目
func NewUpdateProjectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateProjectLogic {
	return &UpdateProjectLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateProjectLogic) UpdateProject(req *types.UpdateProjectReq) (resp *types.UpdateProjectResp, err error) {
	if blocked, guardResp, err := rejectTemplateProjectWrite(l.ctx, l.svcCtx.Projects, req.Id); err != nil {
		return nil, err
	} else if blocked {
		return &types.UpdateProjectResp{YapiResp: guardResp}, nil
	}
	projectType := req.ProjectType
	if projectType == "" {
		projectType = req.ProjectTypeLegacy
	}
	groupID := req.GroupId
	if groupID == 0 {
		groupID = parseInt64String(req.GroupIdLegacy)
	}
	if blocked, guardResp, err := rejectSystemWorkspaceWrite(l.ctx, l.svcCtx.Groups, groupID); err != nil {
		return nil, err
	} else if blocked {
		return &types.UpdateProjectResp{YapiResp: guardResp}, nil
	}
	switchNotice := req.SwitchNotice || req.SwitchNoticeLegacy
	isJSON5 := req.IsJson5 || req.IsJson5Legacy
	code, msg, err := l.svcCtx.ProjectService.Update(l.ctx, projectsvc.UpdateInput{
		ID:           req.Id,
		Name:         req.Name,
		ProjectType:  projectType,
		BasePath:     req.Basepath,
		SwitchNotice: switchNotice,
		Desc:         req.Desc,
		GroupID:      groupID,
		Strict:       req.Strice,
		IsJSON5:      isJSON5,
		Tag:          domainProjectTags(req.Tag),
	})
	if err != nil {
		return nil, err
	}
	return &types.UpdateProjectResp{YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}}, nil
}
