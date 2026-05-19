package apimind

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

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
		client := &http.Client{Timeout: 10 * time.Second}
		httpResp, err := client.Get(req.Url)
		if err != nil {
			return &types.YapiResp{Errcode: 40022, Errmsg: "json 格式有误:" + err.Error(), Data: nil}, nil
		}
		defer httpResp.Body.Close()
		body, err := io.ReadAll(httpResp.Body)
		if err != nil {
			return nil, err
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
	data := map[string]any{
		"project_id": projectID,
		"type":       req.Typ,
		"merge":      req.Merge,
	}

	out := okResp(data)
	return &out, nil
}
