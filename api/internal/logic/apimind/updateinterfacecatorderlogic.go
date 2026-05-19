package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateInterfaceCatOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 分类排序更新
func NewUpdateInterfaceCatOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateInterfaceCatOrderLogic {
	return &UpdateInterfaceCatOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateInterfaceCatOrderLogic) UpdateInterfaceCatOrder(req *types.ReorderReq) (resp *types.InterfaceOpResp, err error) {
	// todo: add your logic here and delete this line

	return
}
