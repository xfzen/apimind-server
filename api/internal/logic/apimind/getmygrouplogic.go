package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMyGroupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取我的个人分组
func NewGetMyGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMyGroupLogic {
	return &GetMyGroupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMyGroupLogic) GetMyGroup(req *types.Empty) (resp *types.GroupMyGroupResp, err error) {
	data := types.GroupInfo{}
	return &types.GroupMyGroupResp{
		YapiResp: okResp(data),
		Data:     data,
	}, nil
}
