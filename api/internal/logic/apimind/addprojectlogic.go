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
	project, code, msg, err := l.svcCtx.ProjectService.Add(l.ctx, projectsvc.AddInput{
		Name:        req.Name,
		BasePath:    req.Basepath,
		Desc:        req.Desc,
		GroupID:     req.GroupId,
		ProjectType: req.ProjectType,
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
