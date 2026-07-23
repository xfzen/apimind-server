package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/contract"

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
	projectID := req.ProjectId
	if projectID == 0 {
		projectID = parseFlexibleInt64(req.ProjectIdLegacy)
	}
	if blocked, guardResp, err := rejectTemplateProjectWrite(l.ctx, l.svcCtx.Projects, projectID); err != nil {
		return nil, err
	} else if blocked {
		return &types.InterfaceCreateResp{YapiResp: guardResp, Data: nil}, nil
	}
	catID := parseFlexibleInt64(req.Catid)
	reqBody := req.ReqBody
	if reqBody == "" {
		reqBody = req.ReqBodyOther
	}
	resBody := req.ResBody
	if resBody == "" {
		resBody = req.ResBodyLegacy
	}
	detail, err := l.svcCtx.ContractService.CreateInterface(l.ctx, manualContractContext(), contract.CreateInterfaceInput{
		ProjectID:           projectID,
		Title:               req.Title,
		Path:                req.Path,
		Method:              req.Method,
		GroupID:             catID,
		Desc:                req.Desc,
		Markdown:            req.Markdown,
		Status:              req.Status,
		ReqQuery:            domainInterfaceKeyValues(req.ReqQuery),
		ReqHeaders:          domainInterfaceKeyValues(req.ReqHeaders),
		ReqParams:           domainInterfaceParams(req.ReqParams),
		ReqBodyType:         req.ReqBodyType,
		ReqBodyForm:         domainInterfaceKeyValues(req.ReqBodyForm),
		ReqBodyOther:        reqBody,
		ReqBodyIsJSONSchema: req.ReqBodyIsJsonSchema,
		ResBodyType:         req.ResBodyType,
		ResBody:             resBody,
		ResBodyIsJSONSchema: req.ResBodyIsJsonSchema,
		CustomFieldValue:    req.CustomFieldValue,
		APIOpened:           req.ApiOpened,
		Tag:                 req.Tag,
	}, manualChangeMeta("create interface "+req.Title))
	if err != nil {
		if resp := contractErrResp(err); resp != nil {
			return &types.InterfaceCreateResp{YapiResp: *resp, Data: nil}, nil
		}
		return nil, err
	}
	iface := domainInterfaceFromContract(detail)
	data := interfaceDetail(&iface)
	return &types.InterfaceCreateResp{
		YapiResp: types.YapiResp{Errcode: 0, Errmsg: "成功！", Data: data},
		Data:     data,
	}, nil
}
