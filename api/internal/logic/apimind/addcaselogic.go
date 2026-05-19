package apimind

import (
	"context"
	"strings"
	"time"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/domain"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddCaseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 新增用例
func NewAddCaseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddCaseLogic {
	return &AddCaseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddCaseLogic) AddCase(req *types.AddCaseReq) (resp *types.YapiResp, err error) {
	colID := parseFlexibleInt64(req.ColId)
	interfaceID := parseFlexibleInt64(req.InterfaceId)
	projectID := parseFlexibleInt64(req.ProjectId)
	if colID <= 0 || interfaceID <= 0 || strings.TrimSpace(req.Casename) == "" {
		return &types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}, nil
	}
	reqParams, err := parseCaseKeyValues(req.ReqParams)
	if err != nil {
		return &types.YapiResp{Errcode: 400, Errmsg: err.Error(), Data: nil}, nil
	}
	reqQuery, err := parseCaseKeyValues(req.ReqQuery)
	if err != nil {
		return &types.YapiResp{Errcode: 400, Errmsg: err.Error(), Data: nil}, nil
	}
	reqHeaders, err := parseCaseKeyValues(req.ReqHeaders)
	if err != nil {
		return &types.YapiResp{Errcode: 400, Errmsg: err.Error(), Data: nil}, nil
	}
	reqBodyForm, err := parseCaseKeyValues(req.ReqBodyForm)
	if err != nil {
		return &types.YapiResp{Errcode: 400, Errmsg: err.Error(), Data: nil}, nil
	}

	now := time.Now().Unix()
	item := &domain.InterfaceCase{
		CaseName:     strings.TrimSpace(req.Casename),
		CollectionID: colID,
		ProjectID:    projectID,
		InterfaceID:  interfaceID,
		AddTime:      now,
		UpTime:       now,
		CaseEnv:      req.CaseEnv,
		ReqParams:    reqParams,
		ReqQuery:     reqQuery,
		ReqHeaders:   reqHeaders,
		ReqBodyType:  req.ReqBodyType,
		ReqBodyForm:  reqBodyForm,
		ReqBodyOther: req.ReqBodyOther,
	}
	if err := l.svcCtx.Cases.Create(l.ctx, item); err != nil {
		return nil, err
	}
	out := okResp(caseLite(*item))
	return &out, nil
}
