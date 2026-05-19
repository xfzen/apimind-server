package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type FindUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取用户详情
func NewFindUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindUserLogic {
	return &FindUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FindUserLogic) FindUser(req *types.UserFindReq) (resp *types.UserFindResp, err error) {
	if req.Id <= 0 {
		return &types.UserFindResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "uid不能为空", Data: nil}}, nil
	}
	user, err := l.svcCtx.Users.FindByID(l.ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return &types.UserFindResp{YapiResp: types.YapiResp{Errcode: 402, Errmsg: "不存在的用户", Data: nil}}, nil
	}
	data := userInfoDetail(user)
	return &types.UserFindResp{YapiResp: okResp(data), Data: data}, nil
}
