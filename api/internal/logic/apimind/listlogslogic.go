package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListLogsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取动态列表
func NewListLogsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListLogsLogic {
	return &ListLogsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListLogsLogic) ListLogs(req *types.LogListReq) (resp *types.LogListResp, err error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	limit := req.PageSize
	if limit <= 0 {
		limit = 20
	}
	logs, err := l.svcCtx.Logs.ListWithPaging(l.ctx, req.Typeid, req.Type, page, limit, req.SelectValue)
	if err != nil {
		return nil, err
	}
	total, err := l.svcCtx.Logs.Count(l.ctx, req.Typeid, req.Type, req.SelectValue)
	if err != nil {
		return nil, err
	}
	list := make([]types.LogItem, 0, len(logs))
	for _, log := range logs {
		list = append(list, logItem(log))
	}
	data := types.PageRespLogItem{List: list, Total: total}
	return &types.LogListResp{
		YapiResp: okResp(data),
		Data:     data,
	}, nil
}
