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
	var catID int64
	if len(req.Catid) > 0 {
		catID = req.Catid[0]
	}
	list, total, err := l.svcCtx.InterfaceService.ListByCategory(l.ctx, catID, page, limit)
	if err != nil {
		return nil, err
	}
	data := types.PageRespInterfaceLite{List: interfaceList(list), Total: total}
	return &types.InterfaceCatListResp{YapiResp: okResp(data), Data: data}, nil
}
