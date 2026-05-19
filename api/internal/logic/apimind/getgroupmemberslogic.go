package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetGroupMembersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取分组成员列表
func NewGetGroupMembersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetGroupMembersLogic {
	return &GetGroupMembersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetGroupMembersLogic) GetGroupMembers(req *types.GroupMemberListReq) (resp *types.GroupMemberListResp, err error) {
	group, err := l.svcCtx.Groups.Get(l.ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if group == nil {
		return &types.GroupMemberListResp{YapiResp: types.YapiResp{Errcode: 404, Errmsg: "分组不存在", Data: nil}}, nil
	}
	list := make([]types.GroupMemberLite, 0, len(group.Members))
	for _, item := range group.Members {
		list = append(list, groupMemberLite(item))
	}
	return &types.GroupMemberListResp{YapiResp: okResp(list), Data: list}, nil
}
