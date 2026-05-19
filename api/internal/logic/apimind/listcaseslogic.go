package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/domain"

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
		caseItem := caseLite(item)
		if iface, err := l.svcCtx.Interfaces.Get(l.ctx, item.InterfaceID); err == nil && iface != nil {
			caseItem.Method = iface.Method
			caseItem.Title = iface.Title
			caseItem.ReqBodyType = iface.ReqBodyType
			caseItem.ResBodyType = iface.ResBodyType
			caseItem.ReqHeaders = mergeCaseHeaders(iface.ReqHeaders, caseItem.ReqHeaders)
			if project, err := l.svcCtx.Projects.Get(l.ctx, iface.ProjectID); err == nil && project != nil {
				caseItem.Path = project.BasePath + iface.Path
			} else {
				caseItem.Path = iface.Path
			}
		}
		data = append(data, caseItem)
	}
	colData := types.ColLite{}
	if col, err := l.svcCtx.Collections.Get(l.ctx, req.ColId); err == nil && col != nil {
		colData = colLite(*col)
	}
	return &types.CaseListResp{YapiResp: okResp(data), Data: data, ColData: colData}, nil
}

func mergeCaseHeaders(defaults []domain.InterfaceKeyValue, current []types.CaseKeyValue) []types.CaseKeyValue {
	if len(defaults) == 0 {
		return current
	}
	byName := make(map[string]types.CaseKeyValue, len(current))
	for _, item := range current {
		byName[item.Name] = item
	}
	out := make([]types.CaseKeyValue, 0, len(defaults))
	for _, item := range defaults {
		if existing, ok := byName[item.Name]; ok {
			out = append(out, existing)
			continue
		}
		enable := true
		if item.Enable != nil {
			enable = *item.Enable
		}
		out = append(out, types.CaseKeyValue{Name: item.Name, Value: item.Value, Enable: enable})
	}
	return out
}
