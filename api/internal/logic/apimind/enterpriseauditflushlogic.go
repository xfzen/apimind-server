// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"context"
	"fmt"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type EnterpriseAuditFlushLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Flush the durable product audit outbox during offboarding
func NewEnterpriseAuditFlushLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EnterpriseAuditFlushLogic {
	return &EnterpriseAuditFlushLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EnterpriseAuditFlushLogic) EnterpriseAuditFlush(req *types.EnterpriseAuditFlushReq) (resp *types.EnterpriseAuditFlushResp, err error) {
	return nil, fmt.Errorf("enterprise audit flush is handled at the authenticated callback boundary")
}
