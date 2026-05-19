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
	cases, err := l.svcCtx.Cases.ListByCollection(l.ctx, req.ColId, nil)
	if err != nil {
		return nil, err
	}

	data := make([]types.CaseLite, 0, len(cases))
	for _, item := range cases {
		data = append(data, caseLite(item))
	}
	return &types.CaseListResp{YapiResp: okResp(data), Data: data}, nil
}
