// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type EnterpriseLogoutLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Revoke the current enterprise product session
func NewEnterpriseLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EnterpriseLogoutLogic {
	return &EnterpriseLogoutLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EnterpriseLogoutLogic) EnterpriseLogout() (resp *types.Empty, err error) {
	// todo: add your logic here and delete this line

	return
}
