package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DelGroupMemberLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除分组成员
func NewDelGroupMemberLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DelGroupMemberLogic {
	return &DelGroupMemberLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DelGroupMemberLogic) DelGroupMember(req *types.GroupMemberReq) (resp *types.GroupOpResp, err error) {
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
	if err := l.svcCtx.Groups.RemoveMember(l.ctx, groupID, memberUID); err != nil {
		return nil, err
	}
	return &types.GroupOpResp{YapiResp: okResp(true)}, nil
}
