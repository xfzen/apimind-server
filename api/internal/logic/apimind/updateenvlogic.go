package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateEnvLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新项目环境配置
func NewUpdateEnvLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateEnvLogic {
	return &UpdateEnvLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateEnvLogic) UpdateEnv(req *types.UpdateEnvReq) (resp *types.UpdateEnvResp, err error) {
	// todo: add your logic here and delete this line

	return
}
