package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/pkg/yapi/password"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateTokenLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新项目 Token
func NewUpdateTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateTokenLogic {
	return &UpdateTokenLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateTokenLogic) UpdateToken(req *types.UpdateTokenReq) (resp *types.UpdateTokenResp, err error) {
	token, err := password.NewSalt()
	if err != nil {
		return nil, err
	}
	if err := l.svcCtx.Tokens.UpdateToken(l.ctx, req.ProjectId, token); err != nil {
		return nil, err
	}
	return &types.UpdateTokenResp{YapiResp: okResp(token), Data: token}, nil
}
