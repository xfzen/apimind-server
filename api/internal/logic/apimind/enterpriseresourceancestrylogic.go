// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type EnterpriseResourceAncestryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Resolve the authorized product resource ancestry
func NewEnterpriseResourceAncestryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EnterpriseResourceAncestryLogic {
	return &EnterpriseResourceAncestryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EnterpriseResourceAncestryLogic) EnterpriseResourceAncestry(req *types.EnterpriseResourceReq) (resp *types.EnterpriseResourceAncestryResp, err error) {
	// todo: add your logic here and delete this line

	return
}
