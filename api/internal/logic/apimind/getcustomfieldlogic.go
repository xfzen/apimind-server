package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCustomFieldLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取自定义接口字段数据
func NewGetCustomFieldLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCustomFieldLogic {
	return &GetCustomFieldLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCustomFieldLogic) GetCustomField(req *types.GetCustomFieldReq) (resp *types.GetCustomFieldResp, err error) {
	data := []types.CustomFieldProject{}

	return &types.GetCustomFieldResp{YapiResp: okResp(data), Data: data}, nil
}
