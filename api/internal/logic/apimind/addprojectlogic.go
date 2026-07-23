package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	projectsvc "apimind/internal/service/project"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddProjectLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建项目
func NewAddProjectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddProjectLogic {
	return &AddProjectLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddProjectLogic) AddProject(req *types.AddProjectReq) (resp *types.AddProjectResp, err error) {
	groupID := req.GroupId
	if groupID == 0 && req.GroupIdLegacy != "" {
		groupID = parseInt64String(req.GroupIdLegacy)
	}
	if blocked, guardResp, err := rejectSystemWorkspaceWrite(l.ctx, l.svcCtx.Groups, groupID); err != nil {
		return nil, err
	} else if blocked {
		return &types.AddProjectResp{YapiResp: guardResp}, nil
	}
	projectType := req.ProjectType
	if projectType == "" {
		projectType = req.ProjectTypeLegacy
	}
	project, code, msg, err := l.svcCtx.ProjectService.Add(l.ctx, projectsvc.AddInput{
		Name:        req.Name,
		BasePath:    req.Basepath,
		Desc:        req.Desc,
		GroupID:     groupID,
		ProjectType: projectType,
		Icon:        req.Icon,
		Color:       req.Color,
	})
	if err != nil {
		return nil, err
	}
	data := projectDetail(project)
	return &types.AddProjectResp{
		YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: data},
		Data:     data,
	}, nil
}
