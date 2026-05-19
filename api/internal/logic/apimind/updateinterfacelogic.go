package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	ifacesvc "apimind/internal/service/interface"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateInterfaceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新接口
func NewUpdateInterfaceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateInterfaceLogic {
	return &UpdateInterfaceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateInterfaceLogic) UpdateInterface(req *types.InterfaceUpdateReq) (resp *types.InterfaceUpdateResp, err error) {
	reqBody := req.ReqBody
	if reqBody == "" {
		reqBody = req.ReqBodyOther
	}
	resBody := req.ResBody
	if resBody == "" {
		resBody = req.ResBodyLegacy
	}
	fields := interfaceUpdateFields(req)
	if req.Raw == "" {
		fields = nil
	}
	code, msg, err := l.svcCtx.InterfaceService.Update(l.ctx, ifacesvc.UpdateInput{
		ID:           req.Id,
		Title:        req.Title,
		Path:         req.Path,
		Method:       req.Method,
		CatID:        parseFlexibleInt64(req.Catid),
		Desc:         req.Desc,
		ReqBodyOther: reqBody,
		ResBody:      resBody,
		Fields:       fields,
	})
	if err != nil {
		return nil, err
	}
	return &types.InterfaceUpdateResp{YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}}, nil
}
