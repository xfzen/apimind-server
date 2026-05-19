package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListAdvMockCasesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 高级Mock用例列表
func NewListAdvMockCasesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAdvMockCasesLogic {
	return &ListAdvMockCasesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListAdvMockCasesLogic) ListAdvMockCases(req *types.AdvMockCaseListReq) (resp *types.AdvMockCaseListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
