// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type EnterpriseResourceResolveLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Resolve one authorized product resource
func NewEnterpriseResourceResolveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EnterpriseResourceResolveLogic {
	return &EnterpriseResourceResolveLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EnterpriseResourceResolveLogic) EnterpriseResourceResolve(req *types.EnterpriseResourceReq) (resp *types.EnterpriseResourceResp, err error) {
	// todo: add your logic here and delete this line

	return
}
