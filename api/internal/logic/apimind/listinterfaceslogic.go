package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListInterfacesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 分页获取接口列表
func NewListInterfacesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListInterfacesLogic {
	return &ListInterfacesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListInterfacesLogic) ListInterfaces(req *types.InterfaceListReq) (resp *types.InterfaceListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
