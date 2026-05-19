package apimind

import (
	"context"
	"strings"
	"time"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"go.mongodb.org/mongo-driver/bson"
)

type UpdateCaseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新用例
func NewUpdateCaseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateCaseLogic {
	return &UpdateCaseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateCaseLogic) UpdateCase(req *types.UpCaseReq) (resp *types.YapiResp, err error) {
	if req.Id <= 0 || strings.TrimSpace(req.Casename) == "" {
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
	testResHeader, err := parseHeader(req.TestResHeader)
	if err != nil {
		return &types.YapiResp{Errcode: 400, Errmsg: err.Error(), Data: nil}, nil
	}

	updates := bson.M{
		"casename":        strings.TrimSpace(req.Casename),
		"case_env":        req.CaseEnv,
		"req_params":      reqParams,
		"req_query":       reqQuery,
		"req_headers":     reqHeaders,
		"req_body_type":   req.ReqBodyType,
		"req_body_form":   reqBodyForm,
		"req_body_other":  req.ReqBodyOther,
		"test_script":     req.TestScript,
		"enable_script":   req.EnableScript,
		"test_res_body":   req.TestResBody,
		"test_res_header": testResHeader,
		"up_time":         time.Now().Unix(),
	}
	if err := l.svcCtx.Cases.Update(l.ctx, req.Id, updates); err != nil {
		return nil, err
	}
	out := okResp(true)
	return &out, nil
}
