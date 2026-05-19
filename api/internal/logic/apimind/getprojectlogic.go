package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProjectLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取项目详情
func NewGetProjectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProjectLogic {
	return &GetProjectLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetProjectLogic) GetProject(req *types.GetProjectReq) (resp *types.GetProjectResp, err error) {
	project, code, msg, err := l.svcCtx.ProjectService.Get(l.ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return &types.GetProjectResp{YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}}, nil
	}
	data := projectDetail(project)
	return &types.GetProjectResp{
		YapiResp: okResp(data),
		Data:     data,
	}, nil
}
