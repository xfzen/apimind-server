package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteInterfaceCatLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除接口分类
func NewDeleteInterfaceCatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteInterfaceCatLogic {
	return &DeleteInterfaceCatLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteInterfaceCatLogic) DeleteInterfaceCat(req *types.InterfaceCatDelReq) (resp *types.InterfaceOpResp, err error) {
	// todo: add your logic here and delete this line

	return
}
