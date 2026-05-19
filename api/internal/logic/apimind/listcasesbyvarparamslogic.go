package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCasesByVarParamsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 按变量依赖获取用例列表
func NewListCasesByVarParamsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCasesByVarParamsLogic {
	return &ListCasesByVarParamsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListCasesByVarParamsLogic) ListCasesByVarParams(req *types.CaseListByVarParamsReq) (resp *types.CaseListByVarParamsResp, err error) {
	// todo: add your logic here and delete this line

	return
}
