package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CheckLoginStateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取登录状态
func NewCheckLoginStateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckLoginStateLogic {
	return &CheckLoginStateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CheckLoginStateLogic) CheckLoginState(req *types.Empty) (resp *types.UserStatusResp, err error) {
	// todo: add your logic here and delete this line

	return
}
