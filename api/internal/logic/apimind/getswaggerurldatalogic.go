package apimind

import (
	"context"
	"encoding/json"
	"net/url"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/pkg/yapi/safehttp"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetSwaggerUrlDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 根据 Swagger URL 获取数据
func NewGetSwaggerUrlDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSwaggerUrlDataLogic {
	return &GetSwaggerUrlDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetSwaggerUrlDataLogic) GetSwaggerUrlData(req *types.SwaggerUrlReq) (resp *types.SwaggerUrlResp, err error) {
	if req.Url == "" {
		return &types.SwaggerUrlResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "url不能为空", Data: nil}}, nil
	}
	target, err := url.QueryUnescape(req.Url)
	if err != nil {
		target = req.Url
	}
	body, err := safehttp.FetchBytes(l.ctx, target, 10<<20)
	if err != nil {
		return &types.SwaggerUrlResp{YapiResp: types.YapiResp{Errcode: 402, Errmsg: err.Error(), Data: nil}}, nil
	}

	var data any
	if err := json.Unmarshal(body, &data); err != nil {
		return &types.SwaggerUrlResp{YapiResp: types.YapiResp{Errcode: 402, Errmsg: err.Error(), Data: nil}}, nil
	}

	return &types.SwaggerUrlResp{YapiResp: okResp(data), Data: data}, nil
}
