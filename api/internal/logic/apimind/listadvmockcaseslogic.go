package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/domain"

	"github.com/zeromicro/go-zero/core/logx"
	"go.mongodb.org/mongo-driver/bson"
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
	cases, code, msg, err := l.svcCtx.AdvMockService.ListCases(l.ctx, req.InterfaceId)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return &types.AdvMockCaseListResp{YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}}, nil
	}

	data := make([]types.AdvMockCaseLite, 0, len(cases))
	for _, item := range cases {
		data = append(data, advMockCaseLite(item, ""))
	}
	return &types.AdvMockCaseListResp{YapiResp: okResp(data), Data: data}, nil
}

func advMockCaseLite(item domain.AdvancedMockCase, username string) types.AdvMockCaseLite {
	return types.AdvMockCaseLite{
		Id:          item.ID,
		InterfaceId: item.InterfaceID,
		ProjectId:   item.ProjectID,
		Ip:          item.IP,
		IpEnable:    item.IPEnable,
		Name:        item.Name,
		Desc:        item.Name,
		Code:        item.Code,
		Delay:       item.Delay,
		Headers:     advCaseKeyValues(item.Headers),
		Params:      mapFromBSON(item.Params),
		Uid:         item.UID,
		Username:    username,
		UpTime:      item.UpTime,
		ResBody:     item.ResBody,
		CaseEnable:  item.CaseEnable,
	}
}

func advCaseKeyValues(values []domain.CaseKeyValue) []types.CaseKeyValue {
	out := make([]types.CaseKeyValue, 0, len(values))
	for _, item := range values {
		out = append(out, types.CaseKeyValue{Name: item.Name, Value: item.Value, Enable: item.Enable})
	}
	return out
}

func mapFromBSON(values bson.M) map[string]interface{} {
	if values == nil {
		return map[string]interface{}{}
	}
	out := map[string]interface{}{}
	for k, v := range values {
		out[k] = v
	}
	return out
}
