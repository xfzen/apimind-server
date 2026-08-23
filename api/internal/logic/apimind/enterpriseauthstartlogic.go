// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type EnterpriseAuthStartLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Begin the same-origin enterprise product login
func NewEnterpriseAuthStartLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EnterpriseAuthStartLogic {
	return &EnterpriseAuthStartLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EnterpriseAuthStartLogic) EnterpriseAuthStart() (resp *types.Empty, err error) {
	// todo: add your logic here and delete this line

	return
}
