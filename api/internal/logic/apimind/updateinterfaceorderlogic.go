package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateInterfaceOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 接口排序更新
func NewUpdateInterfaceOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateInterfaceOrderLogic {
	return &UpdateInterfaceOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateInterfaceOrderLogic) UpdateInterfaceOrder(req *types.ReorderReq) (resp *types.InterfaceOpResp, err error) {
	// todo: add your logic here and delete this line

	return
}
