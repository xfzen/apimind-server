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
	// todo: add your logic here and delete this line

	return
}
