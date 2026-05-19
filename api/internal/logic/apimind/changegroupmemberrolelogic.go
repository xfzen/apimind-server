package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ChangeGroupMemberRoleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改分组成员角色
func NewChangeGroupMemberRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangeGroupMemberRoleLogic {
	return &ChangeGroupMemberRoleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChangeGroupMemberRoleLogic) ChangeGroupMemberRole(req *types.GroupMemberChangeReq) (resp *types.GroupOpResp, err error) {
	if req.GroupId <= 0 || req.UserId <= 0 || req.Role == "" {
		return &types.GroupOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}}, nil
	}
	if err := l.svcCtx.Groups.ChangeMemberRole(l.ctx, req.GroupId, req.UserId, req.Role); err != nil {
		return nil, err
	}
	return &types.GroupOpResp{YapiResp: okResp(true)}, nil
}
