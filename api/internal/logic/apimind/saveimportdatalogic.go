package apimind

import (
	"context"
	"strings"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/contract"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveImportDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 导入接口数据
func NewSaveImportDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveImportDataLogic {
	return &SaveImportDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveImportDataLogic) SaveImportData(req *types.InterfaceImportReq) (resp *types.InterfaceOpResp, err error) {
	if req.ProjectId <= 0 || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Path) == "" {
		return &types.InterfaceOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "项目、接口名称或路径不能为空", Data: nil}}, nil
	}
	if !strings.HasPrefix(strings.TrimSpace(req.Path), "/") {
		return &types.InterfaceOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "path第一位必需为 /", Data: nil}}, nil
	}
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = "GET"
	}
	req.Method = method
	if req.Catid <= 0 {
		cats, err := l.svcCtx.Categories.ListByProject(l.ctx, req.ProjectId)
		if err != nil {
			return nil, err
		}
		if len(cats) > 0 {
			req.Catid = cats[0].ID
		}
	}

	result, err := l.svcCtx.ContractService.UpsertInterface(l.ctx, manualContractContext(), contract.UpsertInterfaceInput{
		CreateInterfaceInput: contract.CreateInterfaceInput{
			ProjectID:           req.ProjectId,
			GroupID:             req.Catid,
			Title:               req.Title,
			Path:                req.Path,
			Method:              method,
			Desc:                req.Desc,
			Markdown:            req.Markdown,
			Status:              req.Status,
			ReqParams:           domainInterfaceParams(req.ReqParams),
			ReqQuery:            domainInterfaceKeyValues(req.ReqQuery),
			ReqHeaders:          domainInterfaceKeyValues(req.ReqHeaders),
			ReqBodyType:         req.ReqBodyType,
			ReqBodyIsJSONSchema: req.ReqBodyIsJsonSchema,
			ReqBodyForm:         domainInterfaceKeyValues(req.ReqBodyForm),
			ReqBodyOther:        req.ReqBodyOther,
			ResBodyType:         req.ResBodyType,
			ResBody:             req.ResBody,
			ResBodyIsJSONSchema: req.ResBodyIsJsonSchema,
			APIOpened:           req.ApiOpened,
			Tag:                 req.Tag,
		},
	}, manualChangeMeta("save imported interface "+req.Title))
	if err != nil {
		if resp := contractErrResp(err); resp != nil {
			return &types.InterfaceOpResp{YapiResp: *resp}, nil
		}
		return nil, err
	}
	item := domainInterfaceFromContract(result.Interface)
	return &types.InterfaceOpResp{YapiResp: okResp(interfaceLite(item))}, nil
}
