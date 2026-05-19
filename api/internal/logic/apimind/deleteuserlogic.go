package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除用户
func NewDeleteUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteUserLogic {
	return &DeleteUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteUserLogic) DeleteUser(req *types.UserFindReq) (resp *types.UserOpResp, err error) {
	if req.Id <= 0 {
		return &types.UserOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "uid不能为空", Data: nil}}, nil
	}
	if err := l.svcCtx.Users.SoftDelete(l.ctx, req.Id); err != nil {
		return nil, err
	}
	if l.svcCtx.Avatars != nil {
		if err := l.svcCtx.Avatars.SoftDelete(l.ctx, req.Id); err != nil {
			return nil, err
		}
	}
	return &types.UserOpResp{YapiResp: okResp(true)}, nil
}
