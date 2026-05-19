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
		return &types.CaseGetResp{YapiResp: notFoundResp("用例不存在")}, nil
	}

	data := caseLite(*item)
	return &types.CaseGetResp{YapiResp: okResp(data), Data: data}, nil
}
