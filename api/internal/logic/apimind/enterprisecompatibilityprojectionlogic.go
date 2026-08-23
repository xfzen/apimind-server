// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type EnterpriseCompatibilityProjectionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Apply one idempotent compatibility member projection
func NewEnterpriseCompatibilityProjectionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EnterpriseCompatibilityProjectionLogic {
	return &EnterpriseCompatibilityProjectionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EnterpriseCompatibilityProjectionLogic) EnterpriseCompatibilityProjection(req *types.EnterpriseCompatibilityProjectionReq) (resp *types.EnterpriseCompatibilityProjectionResp, err error) {
	// todo: add your logic here and delete this line

	return
}
