package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateInterfaceCatOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 分类排序更新
func NewUpdateInterfaceCatOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateInterfaceCatOrderLogic {
	return &UpdateInterfaceCatOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateInterfaceCatOrderLogic) UpdateInterfaceCatOrder(req *types.ReorderReq) (resp *types.InterfaceOpResp, err error) {
	items, err := parseReorderData(req.Data)
	if err != nil {
		return &types.InterfaceOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: err.Error(), Data: nil}}, nil
	}
	for _, item := range items {
		if item.ID <= 0 {
			continue
		}
		if err := l.svcCtx.InterfaceService.UpdateCategoryIndex(l.ctx, item.ID, item.Index); err != nil {
			return nil, err
		}
	}

	return &types.InterfaceOpResp{YapiResp: okResp("成功！")}, nil
}
