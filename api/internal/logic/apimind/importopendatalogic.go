package apimind

import (
	"context"
	"encoding/json"
	"strings"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	importsvc "apimind/internal/service/importer"
	"apimind/pkg/yapi/safehttp"

	"github.com/zeromicro/go-zero/core/logx"
)

type ImportOpenDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// OpenAPI 导入数据
func NewImportOpenDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ImportOpenDataLogic {
	return &ImportOpenDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ImportOpenDataLogic) ImportOpenData(req *types.OpenImportDataReq) (resp *types.YapiResp, err error) {
	projectID, invalid, err := openProjectID(l.ctx, l.svcCtx, req.Token)
	if err != nil || invalid != nil {
		return invalid, err
	}
	content := req.Json
	if req.Url != "" {
		body, err := safehttp.FetchBytes(l.ctx, req.Url, 10<<20)
		if err != nil {
			return &types.YapiResp{Errcode: 40022, Errmsg: "json 格式有误:" + err.Error(), Data: nil}, nil
		}
		content = string(body)
	} else if strings.HasPrefix(content, "http://") || strings.HasPrefix(content, "https://") {
		body, err := safehttp.FetchBytes(l.ctx, content, 10<<20)
		if err != nil {
			return &types.YapiResp{Errcode: 40022, Errmsg: "json 格式有误:" + err.Error(), Data: nil}, nil
		}
		content = string(body)
	}
	if content == "" {
		return &types.YapiResp{Errcode: 40022, Errmsg: "json 或者 url 参数，不能都为空", Data: nil}, nil
	}
	var payload any
	if err := json.Unmarshal([]byte(content), &payload); err != nil {
		return &types.YapiResp{Errcode: 40022, Errmsg: "json 格式有误:" + err.Error(), Data: nil}, nil
	}
	merge := req.Merge
	if merge == "" {
		merge = req.DataSync
	}
	result, err := importsvc.NewService(l.svcCtx.Categories, l.svcCtx.Interfaces).Import(l.ctx, importsvc.Input{
		ProjectID: projectID,
		Type:      req.Typ,
		Merge:     merge,
		UID:       999999,
		Content:   content,
	})
	if err != nil {
		return &types.YapiResp{Errcode: 404, Errmsg: err.Error(), Data: nil}, nil
	}

	out := okResp(map[string]any{
		"project_id": projectID,
		"type":       req.Typ,
		"merge":      merge,
		"created":    result.Created,
		"updated":    result.Updated,
	})
	out.Errmsg = "成功导入接口"
	return &out, nil
}
