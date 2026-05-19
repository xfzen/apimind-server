package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteColLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除集合
func NewDeleteColLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteColLogic {
	return &DeleteColLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteColLogic) DeleteCol(req *types.DelColReq) (resp *types.YapiResp, err error) {
	// todo: add your logic here and delete this line

	return
}
