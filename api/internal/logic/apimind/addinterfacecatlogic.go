package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddInterfaceCatLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 新增接口分类
func NewAddInterfaceCatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddInterfaceCatLogic {
	return &AddInterfaceCatLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddInterfaceCatLogic) AddInterfaceCat(req *types.InterfaceCatReq) (resp *types.InterfaceOpResp, err error) {
	projectID := req.ProjectId
	if projectID == 0 {
		projectID = parseFlexibleInt64(req.ProjectIdLegacy)
	}
	cat, code, msg, err := l.svcCtx.InterfaceService.AddCategory(l.ctx, projectID, req.Name, req.Desc)
	if err != nil {
		return nil, err
	}
	return &types.InterfaceOpResp{YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: cat}}, nil
}
