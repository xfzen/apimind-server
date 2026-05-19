package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteInterfaceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除接口
func NewDeleteInterfaceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteInterfaceLogic {
	return &DeleteInterfaceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteInterfaceLogic) DeleteInterface(req *types.InterfaceDelReq) (resp *types.InterfaceOpResp, err error) {
	// todo: add your logic here and delete this line

	return
}
