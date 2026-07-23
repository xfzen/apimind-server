package apimind

import (
	"context"
	"encoding/json"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/pkg/yapi/mockschema"

	"github.com/zeromicro/go-zero/core/logx"
)

type Schema2JsonLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Schema 转示例 JSON
func NewSchema2JsonLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Schema2JsonLogic {
	return &Schema2JsonLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *Schema2JsonLogic) Schema2Json(req *types.Schema2JsonReq) (resp *types.Schema2JsonResp, err error) {
	if req.Schema == "" {
		return &types.Schema2JsonResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "schema不能为空", Data: nil}}, nil
	}
	var schemaJSON []byte
	if err := json.Unmarshal([]byte(req.Schema), new(any)); err == nil {
		schemaJSON = []byte(req.Schema)
	} else {
		encoded, marshalErr := json.Marshal(req.Schema)
		if marshalErr != nil {
			return nil, marshalErr
		}
		schemaJSON = encoded
	}
	data, err := mockschema.MockDraft04(schemaJSON, 1)
	if err != nil {
		return &types.Schema2JsonResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: err.Error(), Data: nil}}, nil
	}

	return &types.Schema2JsonResp{YapiResp: okResp(data), Data: data}, nil
}
