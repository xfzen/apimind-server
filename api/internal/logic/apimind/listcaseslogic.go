package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCasesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取集合用例列表
func NewListCasesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCasesLogic {
	return &ListCasesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListCasesLogic) ListCases(req *types.CaseListReq) (resp *types.CaseListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
