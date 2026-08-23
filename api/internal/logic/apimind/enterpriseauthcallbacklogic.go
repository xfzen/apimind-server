// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type EnterpriseAuthCallbackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Complete the same-origin enterprise product login
func NewEnterpriseAuthCallbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EnterpriseAuthCallbackLogic {
	return &EnterpriseAuthCallbackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EnterpriseAuthCallbackLogic) EnterpriseAuthCallback(req *types.EnterpriseAuthCallbackReq) (resp *types.Empty, err error) {
	// todo: add your logic here and delete this line

	return
}
