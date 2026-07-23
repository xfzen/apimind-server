package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListOpenInterfacesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取开放接口列表
func NewListOpenInterfacesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListOpenInterfacesLogic {
	return &ListOpenInterfacesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListOpenInterfacesLogic) ListOpenInterfaces(req *types.ListOpenReq) (resp *types.ListOpenResp, err error) {
	if req.ProjectId <= 0 {
		return &types.ListOpenResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "项目id不能为空", Data: nil}}, nil
	}
	project, err := l.svcCtx.Projects.Get(l.ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return &types.ListOpenResp{YapiResp: types.YapiResp{Errcode: 406, Errmsg: "不存在的项目", Data: nil}}, nil
	}
	cats, err := l.svcCtx.Categories.ListByProject(l.ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}

	data := make([]types.InterfaceOpenLite, 0)
	for _, cat := range cats {
		items, err := l.svcCtx.Interfaces.ListByStatus(l.ctx, cat.ID, "open")
		if err != nil {
			return nil, err
		}
		for _, item := range items {
			data = append(data, interfaceOpenLite(item, project.BasePath))
		}
	}
	return &types.ListOpenResp{YapiResp: okResp(data), Data: data}, nil
}
