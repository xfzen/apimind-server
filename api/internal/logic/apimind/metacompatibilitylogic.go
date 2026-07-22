package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type MetaCompatibilityLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 公开 YApi HTTP 兼容元数据
func NewMetaCompatibilityLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MetaCompatibilityLogic {
	return &MetaCompatibilityLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MetaCompatibilityLogic) MetaCompatibility() (resp *types.MetaCompatibilityResp, err error) {
	return &types.MetaCompatibilityResp{
		Errcode: 0,
		Errmsg:  "成功！",
		Data: types.MetaCompatibilityData{
			HttpApi:        "yapi-http-v1",
			Mcp:            "apimind-mcp-v1",
			DatabaseSchema: "yapi-mongo-v1",
			Storage:        "mongodb",
		},
	}, nil
}
