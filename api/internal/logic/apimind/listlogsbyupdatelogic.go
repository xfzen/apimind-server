package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListLogsByUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 增量更新动态列表
func NewListLogsByUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListLogsByUpdateLogic {
	return &ListLogsByUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListLogsByUpdateLogic) ListLogsByUpdate(req *types.ListByUpdateReq) (resp *types.ListByUpdateResp, err error) {
	// todo: add your logic here and delete this line

	return
}
