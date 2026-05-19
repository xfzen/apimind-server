package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCaseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取用例详情
func NewGetCaseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCaseLogic {
	return &GetCaseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCaseLogic) GetCase(req *types.CaseGetReq) (resp *types.CaseGetResp, err error) {
	item, err := l.svcCtx.Cases.Get(l.ctx, req.Caseid)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return &types.CaseGetResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "不存在的case", Data: nil}}, nil
	}

	iface, err := l.svcCtx.Interfaces.Get(l.ctx, item.InterfaceID)
	if err != nil {
		return nil, err
	}
	if iface == nil {
		return &types.CaseGetResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "找不到对应的接口，请联系管理员", Data: nil}}, nil
	}
	project, err := l.svcCtx.Projects.Get(l.ctx, iface.ProjectID)
	if err != nil {
		return nil, err
	}
	data := enrichCaseWithInterface(*item, iface, project)
	return &types.CaseGetResp{YapiResp: okResp(data), Data: data}, nil
}
