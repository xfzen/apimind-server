// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type EnterpriseResourceSearchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Search product resources through an ECP machine credential and signed delegation
func NewEnterpriseResourceSearchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EnterpriseResourceSearchLogic {
	return &EnterpriseResourceSearchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *EnterpriseResourceSearchLogic) EnterpriseResourceSearch(req *types.EnterpriseResourceSearchReq) (resp *types.EnterpriseResourceSearchResp, err error) {
	// todo: add your logic here and delete this line

	return
}
