package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	usersvc "apimind/internal/service/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 用户注册
func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterReq) (resp *types.RegisterResp, err error) {
	result, _, err := l.svcCtx.UserService.Register(l.ctx, usersvc.RegisterInput{
		Email:    req.Email,
		Password: req.Password,
		Username: req.Username,
	})
	if err != nil {
		return nil, err
	}
	resp = &types.RegisterResp{
		YapiResp: types.YapiResp{Errcode: result.ErrCode, Errmsg: result.ErrMsg},
	}
	if result.User != nil {
		resp.Data = userInfoDetail(result.User)
	}
	return resp, nil
}
