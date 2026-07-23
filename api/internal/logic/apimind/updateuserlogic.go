package apimind

import (
	"context"
	"strings"
	"time"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"go.mongodb.org/mongo-driver/bson"
)

type UpdateUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新用户信息
func NewUpdateUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserLogic {
	return &UpdateUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateUserLogic) UpdateUser(req *types.UserUpdateReq) (resp *types.UserOpResp, err error) {
	if req.Uid <= 0 {
		return &types.UserOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "uid不能为空", Data: nil}}, nil
	}
	current, err := l.svcCtx.Users.FindByID(l.ctx, req.Uid)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return &types.UserOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "uid不存在", Data: nil}}, nil
	}
	updates := bson.M{"up_time": time.Now().Unix()}
	username := strings.TrimSpace(req.Username)
	email := strings.TrimSpace(req.Email)
	if username != "" {
		updates["username"] = username
	} else {
		username = current.Username
	}
	if email != "" {
		existing, err := l.svcCtx.Users.FindByEmail(l.ctx, email)
		if err != nil {
			return nil, err
		}
		if existing != nil && existing.ID != req.Uid {
			return &types.UserOpResp{YapiResp: types.YapiResp{Errcode: 401, Errmsg: "该email已经注册", Data: nil}}, nil
		}
		updates["email"] = email
	} else {
		email = current.Email
	}
	if strings.TrimSpace(req.Role) != "" {
		updates["role"] = strings.TrimSpace(req.Role)
	}
	if err := l.svcCtx.Groups.UpdateMemberProfile(l.ctx, req.Uid, username, email); err != nil {
		return nil, err
	}
	if err := l.svcCtx.Projects.UpdateMemberProfile(l.ctx, req.Uid, username, email); err != nil {
		return nil, err
	}
	if err := l.svcCtx.Users.Update(l.ctx, req.Uid, updates); err != nil {
		return nil, err
	}
	return &types.UserOpResp{YapiResp: okResp(true)}, nil
}
