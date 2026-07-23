package apimind

import (
	"context"
	"sort"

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
		iface, err := l.svcCtx.Interfaces.Get(l.ctx, item.InterfaceID)
		if err != nil {
			return nil, err
		}
		if iface == nil {
			_ = l.svcCtx.Cases.SoftDelete(l.ctx, item.ID)
			continue
		}
		project, err := l.svcCtx.Projects.Get(l.ctx, iface.ProjectID)
		if err != nil {
			return nil, err
		}
		data = append(data, enrichCaseWithInterface(item, iface, project))
	}
	sort.SliceStable(data, func(i, j int) bool { return data[i].Index < data[j].Index })
	colData := types.ColLite{}
	if col, err := l.svcCtx.Collections.Get(l.ctx, req.ColId); err == nil && col != nil {
		colData = colLite(*col)
	}
	return &types.CaseListResp{YapiResp: okResp(data), Data: data, ColData: colData}, nil
}
