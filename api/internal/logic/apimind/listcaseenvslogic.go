package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCaseEnvsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取集合环境列表
func NewListCaseEnvsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCaseEnvsLogic {
	return &ListCaseEnvsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListCaseEnvsLogic) ListCaseEnvs(req *types.CaseEnvListReq) (resp *types.CaseEnvListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
