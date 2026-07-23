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
	groupID := req.Id
	if groupID == 0 {
		groupID = req.GroupId
	}
	memberUIDs := parseFlexibleInt64List(req.MemberUids)
	if len(memberUIDs) == 0 {
		if req.MemberUid > 0 {
			memberUIDs = []int64{req.MemberUid}
		} else if req.UserId > 0 {
			memberUIDs = []int64{req.UserId}
		}
	}
	if groupID <= 0 || len(memberUIDs) == 0 {
		return &types.GroupOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}}, nil
	}
	role := yapiMemberRole(req.Role)
	addMembers := make([]domain.GroupMember, 0, len(memberUIDs))
	addResp := make([]types.GroupMemberLite, 0, len(memberUIDs))
	existResp := make([]types.GroupMemberLite, 0)
	noMembers := make([]int64, 0)
	for _, uid := range memberUIDs {
		count, err := l.svcCtx.Groups.CountMemberOccurrences(l.ctx, groupID, uid)
		if err != nil {
			return nil, err
		}
		user, err := l.svcCtx.Users.FindByID(l.ctx, uid)
		if err != nil {
			return nil, err
		}
		if count > 0 {
			if user != nil {
				existResp = append(existResp, types.GroupMemberLite{Id: uid, Username: user.Username, Email: user.Email, Role: role})
			}
			continue
		}
		if user == nil {
			noMembers = append(noMembers, uid)
			continue
		}
		member := domain.GroupMember{UID: uid, Username: user.Username, Email: user.Email, Role: role}
		addMembers = append(addMembers, member)
		addResp = append(addResp, groupMemberLite(member))
	}
	if len(addMembers) > 0 {
		if err := l.svcCtx.Groups.AddMembers(l.ctx, groupID, addMembers); err != nil {
			return nil, err
		}
	}
	return &types.GroupOpResp{YapiResp: okResp(map[string]any{
		"result":        true,
		"add_members":   addResp,
		"exist_members": existResp,
		"no_members":    noMembers,
	})}, nil
}
