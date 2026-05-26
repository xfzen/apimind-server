package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/contract"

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
	if blocked, guardResp, err := rejectTemplateInterfaceWrite(l.ctx, l.svcCtx.Interfaces, l.svcCtx.Projects, req.Id); err != nil {
		return nil, err
	} else if blocked {
		return &types.InterfaceUpdateResp{YapiResp: guardResp}, nil
	}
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
	_, err = l.svcCtx.ContractService.UpdateInterface(l.ctx, manualContractContext(), contract.UpdateInterfaceInput{
		ID:           req.Id,
		Fields:       fields,
		Title:        req.Title,
		Path:         req.Path,
		Method:       req.Method,
		GroupID:      parseFlexibleInt64(req.Catid),
		Desc:         req.Desc,
		ReqBodyOther: reqBody,
		ResBody:      resBody,
	}, manualChangeMeta("update interface "+req.Title))
	if err != nil {
		if resp := contractErrResp(err); resp != nil {
			return &types.InterfaceUpdateResp{YapiResp: *resp}, nil
		}
		return nil, err
	}
	return &types.InterfaceUpdateResp{YapiResp: types.YapiResp{Errcode: 0, Errmsg: "成功！", Data: nil}}, nil
}
