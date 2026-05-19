package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateInterfaceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新接口
func NewUpdateInterfaceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateInterfaceLogic {
	return &UpdateInterfaceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateInterfaceLogic) UpdateInterface(req *types.InterfaceUpdateReq) (resp *types.InterfaceUpdateResp, err error) {
	// todo: add your logic here and delete this line

	return
}
