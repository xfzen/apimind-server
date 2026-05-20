package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

func GetAdvMock(ctx context.Context, svcCtx *svc.ServiceContext, req *types.AdvMockReq) (*types.YapiResp, error) {
	data, code, msg, err := svcCtx.AdvMockService.GetMock(ctx, req.InterfaceId)
	return yapiResp(data, code, msg, err)
}

func SaveAdvMock(ctx context.Context, svcCtx *svc.ServiceContext, req *types.AdvMockReq) (*types.YapiResp, error) {
	uid := int64(999999)
	data, code, msg, err := svcCtx.AdvMockService.SaveMock(ctx, domain.AdvancedMock{
		InterfaceID: req.InterfaceId,
		ProjectID:   req.ProjectId,
		MockScript:  req.MockScript,
		Enable:      req.Enable,
		UID:         uid,
	})
	return yapiResp(data, code, msg, err)
}

func GetAdvMockCase(ctx context.Context, svcCtx *svc.ServiceContext, req *types.AdvMockCaseGetReq) (*types.YapiResp, error) {
	data, code, msg, err := svcCtx.AdvMockService.GetCase(ctx, req.Id)
	return yapiResp(data, code, msg, err)
}

func SaveAdvMockCase(ctx context.Context, svcCtx *svc.ServiceContext, req *types.AdvMockCaseReq) (*types.YapiResp, error) {
	uid := req.Uid
	if uid == 0 {
		uid = 999999
	}
	data, code, msg, err := svcCtx.AdvMockService.SaveCase(ctx, domain.AdvancedMockCase{
		ID:          req.Id,
		InterfaceID: req.InterfaceId,
		ProjectID:   req.ProjectId,
		IP:          req.Ip,
		IPEnable:    req.IpEnable,
		Name:        req.Name,
		Code:        req.Code,
		Delay:       req.Delay,
		Headers:     domainCaseKeyValues(req.Headers),
		Params:      bson.M(req.Params),
		UID:         uid,
		ResBody:     req.ResBody,
		CaseEnable:  req.CaseEnable,
	})
	return yapiResp(data, code, msg, err)
}

func DeleteAdvMockCase(ctx context.Context, svcCtx *svc.ServiceContext, req *types.AdvMockCaseDeleteReq) (*types.YapiResp, error) {
	data, code, msg, err := svcCtx.AdvMockService.DeleteCase(ctx, req.Id)
	return yapiResp(data, code, msg, err)
}

func HideAdvMockCase(ctx context.Context, svcCtx *svc.ServiceContext, req *types.AdvMockCaseHideReq) (*types.YapiResp, error) {
	data, code, msg, err := svcCtx.AdvMockService.HideCase(ctx, req.Id, req.Enable)
	return yapiResp(data, code, msg, err)
}

func domainCaseKeyValues(values []types.CaseKeyValue) []domain.CaseKeyValue {
	out := make([]domain.CaseKeyValue, 0, len(values))
	for _, item := range values {
		out = append(out, domain.CaseKeyValue{Name: item.Name, Value: item.Value, Enable: item.Enable})
	}
	return out
}

func yapiResp(data any, code int64, msg string, err error) (*types.YapiResp, error) {
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return &types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}, nil
	}
	out := okResp(data)
	return &out, nil
}
