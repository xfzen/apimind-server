package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddInterfaceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 新增接口
func NewAddInterfaceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddInterfaceLogic {
	return &AddInterfaceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddInterfaceLogic) AddInterface(req *types.InterfaceCreateReq) (resp *types.InterfaceCreateResp, err error) {
	// todo: add your logic here and delete this line

	return
}
