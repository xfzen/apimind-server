package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListInterfacesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 分页获取接口列表
func NewListInterfacesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListInterfacesLogic {
	return &ListInterfacesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListInterfacesLogic) ListInterfaces(req *types.InterfaceListReq) (resp *types.InterfaceListResp, err error) {
	page, limit := pageReq(req.Page, req.PageSize)
	if req.Limit == "all" {
		limit = 10000
	} else if req.Limit != "" {
		if parsed := parseInt64String(req.Limit); parsed > 0 {
			limit = parsed
		}
	}
	projectID := req.ProjectId
	if projectID == 0 {
		projectID = parseInt64String(req.ProjectIdLegacy)
	}
	list, count, err := l.svcCtx.InterfaceService.List(l.ctx, projectID, page, limit, req.Status, req.Tag)
	if err != nil {
		return nil, err
	}
	data := types.PageRespInterfaceLite{List: interfaceList(list), Count: count, Total: pageTotal(count, limit)}
	return &types.InterfaceListResp{YapiResp: okResp(data), Data: data}, nil
}
