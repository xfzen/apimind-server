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
	groupID := req.Id
	if groupID == 0 {
		groupID = req.GroupId
	}
	memberUID := req.MemberUid
	if memberUID == 0 {
		memberUID = req.UserId
	}
	if groupID <= 0 || memberUID <= 0 {
		return &types.GroupOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}}, nil
	}
	count, err := l.svcCtx.Groups.CountMemberOccurrences(l.ctx, groupID, memberUID)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return &types.GroupOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "分组成员不存在", Data: nil}}, nil
	}
	if err := l.svcCtx.Groups.ChangeMemberRole(l.ctx, groupID, memberUID, yapiMemberRole(req.Role)); err != nil {
		return nil, err
	}
	return &types.GroupOpResp{YapiResp: okResp(true)}, nil
}
