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
	code, msg, err := l.svcCtx.ProjectService.Update(l.ctx, projectsvc.UpdateInput{
		ID:           req.Id,
		Name:         req.Name,
		ProjectType:  req.ProjectType,
		BasePath:     req.Basepath,
		SwitchNotice: req.SwitchNotice,
		Desc:         req.Desc,
		GroupID:      req.GroupId,
		Strict:       req.Strice,
		IsJSON5:      req.IsJson5,
		Tag:          domainProjectTags(req.Tag),
	})
	if err != nil {
		return nil, err
	}
	return &types.UpdateProjectResp{YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}}, nil
}
