package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateInterfaceCatLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新接口分类
func NewUpdateInterfaceCatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateInterfaceCatLogic {
	return &UpdateInterfaceCatLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateInterfaceCatLogic) UpdateInterfaceCat(req *types.InterfaceCatChangeReq) (resp *types.InterfaceOpResp, err error) {
	code, msg, err := l.svcCtx.InterfaceService.UpdateCategory(l.ctx, req.Catid, req.Name, req.Desc)
	if err != nil {
		return nil, err
	}
	return &types.InterfaceOpResp{YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}}, nil
}
