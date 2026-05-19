package apimind

import (
	"context"
	"sort"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCollectionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取集合列表
func NewListCollectionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCollectionsLogic {
	return &ListCollectionsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListCollectionsLogic) ListCollections(req *types.ColListReq) (resp *types.ColListResp, err error) {
	cols, err := l.svcCtx.Collections.ListByProject(l.ctx, req.ProjectId, nil)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(cols, func(i, j int) bool { return cols[i].Index < cols[j].Index })

	data := make([]types.ColLite, 0, len(cols))
	for _, col := range cols {
		item := colLite(col)
		cases, err := l.svcCtx.Cases.ListByCollection(l.ctx, col.ID, nil)
		if err != nil {
			return nil, err
		}
		sort.SliceStable(cases, func(i, j int) bool { return cases[i].Index < cases[j].Index })
		item.CaseList = make([]types.CaseLite, 0, len(cases))
		for _, c := range cases {
			caseItem := caseLite(c)
			if iface, err := l.svcCtx.Interfaces.Get(l.ctx, c.InterfaceID); err == nil && iface != nil {
				caseItem.Path = iface.Path
			}
			item.CaseList = append(item.CaseList, caseItem)
		}
		data = append(data, item)
	}
	return &types.ColListResp{YapiResp: okResp(data), Data: data}, nil
}
