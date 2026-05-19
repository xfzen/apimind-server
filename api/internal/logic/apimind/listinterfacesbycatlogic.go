package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListInterfacesByCatLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 分页获取分类下接口列表
func NewListInterfacesByCatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListInterfacesByCatLogic {
	return &ListInterfacesByCatLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListInterfacesByCatLogic) ListInterfacesByCat(req *types.InterfaceCatListReq) (resp *types.InterfaceCatListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
