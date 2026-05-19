package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetInterfaceMenuLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取接口菜单树
func NewGetInterfaceMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetInterfaceMenuLogic {
	return &GetInterfaceMenuLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetInterfaceMenuLogic) GetInterfaceMenu(req *types.InterfaceMenuReq) (resp *types.InterfaceMenuResp, err error) {
	// todo: add your logic here and delete this line

	return
}
