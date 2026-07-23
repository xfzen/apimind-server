package apimind

import (
	"context"
	"encoding/json"
	"sort"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/domain"
	"apimind/pkg/yapi/mockschema"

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

	data := make([]types.CaseVarParamLite, 0, len(cases))
	for _, item := range cases {
		iface, err := l.svcCtx.Interfaces.Get(l.ctx, item.InterfaceID)
		if err != nil {
			return nil, err
		}
		if iface == nil {
			_ = l.svcCtx.Cases.SoftDelete(l.ctx, item.ID)
			continue
		}
		data = append(data, types.CaseVarParamLite{
			Id:       item.ID,
			Casename: item.CaseName,
			Body:     responseBodyForVariableParams(*iface),
			Params:   requestParamsForVariableParams(*iface),
			Index:    item.Index,
		})
	}
	sort.SliceStable(data, func(i, j int) bool { return data[i].Index < data[j].Index })
	return &types.CaseListByVarParamsResp{YapiResp: okResp(data), Data: data}, nil
}

func responseBodyForVariableParams(iface domain.Interface) any {
	if iface.ResBodyIsJSONSchema && iface.ResBody != "" {
		if value, err := mockschema.MockDraft04([]byte(iface.ResBody), 1); err == nil {
			return ensureObject(value)
		}
	}
	return parseJSONObject(iface.ResBody)
}

func requestParamsForVariableParams(iface domain.Interface) any {
	params := make(map[string]any)
	for _, item := range iface.ReqParams {
		params[item.Name] = ""
	}
	for _, item := range iface.ReqQuery {
		params[item.Name] = ""
	}
	if iface.ReqBodyType == "form" {
		for _, item := range iface.ReqBodyForm {
			params[item.Name] = ""
		}
		return params
	}
	bodyParams := parseJSONObject(iface.ReqBodyOther)
	if iface.ReqBodyIsJSONSchema && iface.ReqBodyOther != "" {
		if value, err := mockschema.MockDraft04([]byte(iface.ReqBodyOther), 1); err == nil {
			bodyParams = ensureObject(value)
		}
	}
	for key, value := range bodyParams {
		params[key] = value
	}
	return params
}

func parseJSONObject(raw string) map[string]any {
	if raw == "" {
		return map[string]any{}
	}
	var value any
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return map[string]any{}
	}
	return ensureObject(value)
}

func ensureObject(value any) map[string]any {
	if object, ok := value.(map[string]any); ok {
		return object
	}
	return map[string]any{}
}
