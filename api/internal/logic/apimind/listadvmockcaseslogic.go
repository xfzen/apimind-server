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
	if req.InterfaceId <= 0 {
		return &types.AdvMockCaseListResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "interfaceId不能为空", Data: nil}}, nil
	}
	cases, err := l.svcCtx.Cases.ListByInterface(l.ctx, req.InterfaceId, nil)
	if err != nil {
		return nil, err
	}

	data := make([]types.AdvMockCaseLite, 0, len(cases))
	for _, item := range cases {
		data = append(data, types.AdvMockCaseLite{
			Id:          item.ID,
			InterfaceId: item.InterfaceID,
			Name:        item.CaseName,
			Desc:        item.TestStatus,
		})
	}
	return &types.AdvMockCaseListResp{YapiResp: okResp(data), Data: data}, nil
}
