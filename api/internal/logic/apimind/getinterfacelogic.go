package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetInterfaceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取接口详情
func NewGetInterfaceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetInterfaceLogic {
	return &GetInterfaceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetInterfaceLogic) GetInterface(req *types.InterfaceGetReq) (resp *types.InterfaceGetResp, err error) {
	iface, code, msg, err := l.svcCtx.InterfaceService.Get(l.ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return &types.InterfaceGetResp{YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}}, nil
	}
	data := interfaceDetail(iface)
	return &types.InterfaceGetResp{YapiResp: okResp(data), Data: data}, nil
}
