package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/pkg/yapi/password"

	"github.com/zeromicro/go-zero/core/logx"
	"go.mongodb.org/mongo-driver/bson"
)

type ChangePasswordLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改密码
func NewChangePasswordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangePasswordLogic {
	return &ChangePasswordLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChangePasswordLogic) ChangePassword(req *types.ChangePasswordReq) (resp *types.UserOpResp, err error) {
	if req.Uid <= 0 {
		return &types.UserOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "uid不能为空", Data: nil}}, nil
	}
	if req.Password == "" {
		return &types.UserOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "密码不能为空", Data: nil}}, nil
	}
	user, err := l.svcCtx.Users.FindByID(l.ctx, req.Uid)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return &types.UserOpResp{YapiResp: types.YapiResp{Errcode: 402, Errmsg: "不存在的用户", Data: nil}}, nil
	}
	if req.OldPassword != "" && !password.Verify(req.OldPassword, user.Passsalt, user.Password) {
		return &types.UserOpResp{YapiResp: types.YapiResp{Errcode: 402, Errmsg: "旧密码错误", Data: nil}}, nil
	}
	salt, err := password.NewSalt()
	if err != nil {
		return nil, err
	}
	if err := l.svcCtx.Users.Update(l.ctx, req.Uid, bson.M{
		"password": password.Hash(req.Password, salt),
		"passsalt": salt,
	}); err != nil {
		return nil, err
	}
	return &types.UserOpResp{YapiResp: okResp(true)}, nil
}
