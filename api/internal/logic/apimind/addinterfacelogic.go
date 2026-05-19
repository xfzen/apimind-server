package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	ifacesvc "apimind/internal/service/interface"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddInterfaceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 新增接口
func NewAddInterfaceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddInterfaceLogic {
	return &AddInterfaceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddInterfaceLogic) AddInterface(req *types.InterfaceCreateReq) (resp *types.InterfaceCreateResp, err error) {
	iface, code, msg, err := l.svcCtx.InterfaceService.Add(l.ctx, ifacesvc.AddInput{
		ProjectID: req.ProjectId,
		Title:     req.Title,
		Path:      req.Path,
		Method:    req.Method,
		CatID:     req.Catid,
		Desc:      req.Desc,
		ReqBody:   req.ReqBody,
		ResBody:   req.ResBody,
	})
	if err != nil {
		return nil, err
	}
	data := interfaceDetail(iface)
	return &types.InterfaceCreateResp{
		YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: data},
		Data:     data,
	}, nil
}
