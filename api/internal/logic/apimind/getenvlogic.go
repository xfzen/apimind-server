package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetEnvLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取项目环境配置
func NewGetEnvLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetEnvLogic {
	return &GetEnvLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetEnvLogic) GetEnv(req *types.GetEnvReq) (resp *types.GetEnvResp, err error) {
	// todo: add your logic here and delete this line

	return
}
