package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/domain"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddGroupMemberLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 添加分组成员
func NewAddGroupMemberLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddGroupMemberLogic {
	return &AddGroupMemberLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddGroupMemberLogic) AddGroupMember(req *types.GroupMemberReq) (resp *types.GroupOpResp, err error) {
	if req.GroupId <= 0 || req.UserId <= 0 {
		return &types.GroupOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}}, nil
	}
	user, err := l.svcCtx.Users.FindByID(l.ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return &types.GroupOpResp{YapiResp: types.YapiResp{Errcode: 404, Errmsg: "用户不存在", Data: nil}}, nil
	}
	count, err := l.svcCtx.Groups.CountMemberOccurrences(l.ctx, req.GroupId, req.UserId)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		err = l.svcCtx.Groups.AddMembers(l.ctx, req.GroupId, []domain.GroupMember{{
			UID: req.UserId, Username: user.Username, Email: user.Email, Role: "dev",
		}})
		if err != nil {
			return nil, err
		}
	}
	return &types.GroupOpResp{YapiResp: okResp(true)}, nil
}
