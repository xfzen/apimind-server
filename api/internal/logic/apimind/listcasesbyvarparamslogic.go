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
	cases, err := l.svcCtx.Cases.ListByCollection(l.ctx, req.ColId, nil)
	if err != nil {
		return nil, err
	}

	data := make([]types.CaseLite, 0, len(cases))
	for _, item := range cases {
		data = append(data, caseLite(item))
	}
	return &types.CaseListByVarParamsResp{YapiResp: okResp(data), Data: data}, nil
}
