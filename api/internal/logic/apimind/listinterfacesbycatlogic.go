package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListInterfacesByCatLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 分页获取分类下接口列表
func NewListInterfacesByCatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListInterfacesByCatLogic {
	return &ListInterfacesByCatLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListInterfacesByCatLogic) ListInterfacesByCat(req *types.InterfaceCatListReq) (resp *types.InterfaceCatListResp, err error) {
	page, limit := pageReq(req.Page, req.PageSize)
	if req.Limit != "" {
		if parsed := parseInt64String(req.Limit); parsed > 0 {
			limit = parsed
		}
	}
	if len(req.Catid) == 0 || req.Catid[0] <= 0 {
		return &types.InterfaceCatListResp{
			YapiResp: types.YapiResp{Errcode: 400, Errmsg: "catid不能为空", Data: nil},
		}, nil
	}
	list, count, err := l.svcCtx.InterfaceService.ListByCategory(l.ctx, req.Catid[0], page, limit, req.Status, req.Tag)
	if err != nil {
		return nil, err
	}
	data := types.PageRespInterfaceLite{List: interfaceList(list), Count: count, Total: pageTotal(count, limit)}
	return &types.InterfaceCatListResp{YapiResp: okResp(data), Data: data}, nil
}
