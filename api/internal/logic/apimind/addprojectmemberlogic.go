package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/domain"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddProjectMemberLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 添加项目成员
func NewAddProjectMemberLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddProjectMemberLogic {
	return &AddProjectMemberLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddProjectMemberLogic) AddProjectMember(req *types.MemberOpReq) (resp *types.ProjectOpResp, err error) {
	memberUIDs := parseFlexibleInt64List(req.MemberUids)
	if len(memberUIDs) == 0 {
		if req.MemberUid > 0 {
			memberUIDs = []int64{req.MemberUid}
		} else if req.UserId > 0 {
			memberUIDs = []int64{req.UserId}
		}
	}
	if req.Id <= 0 || len(memberUIDs) == 0 {
		return &types.ProjectOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}}, nil
	}
	role := yapiMemberRole(req.Role)
	addMembers := make([]domain.ProjectMember, 0, len(memberUIDs))
	addResp := make([]types.MemberLite, 0, len(memberUIDs))
	existResp := make([]types.MemberLite, 0)
	noMembers := make([]int64, 0)
	for _, uid := range memberUIDs {
		count, err := l.svcCtx.Projects.CountMemberOccurrences(l.ctx, req.Id, uid)
		if err != nil {
			return nil, err
		}
		user, err := l.svcCtx.Users.FindByID(l.ctx, uid)
		if err != nil {
			return nil, err
		}
		if count > 0 {
			if user != nil {
				existResp = append(existResp, types.MemberLite{Id: uid, Username: user.Username, Email: user.Email, Role: role, EmailNotice: true})
			}
			continue
		}
		if user == nil {
			noMembers = append(noMembers, uid)
			continue
		}
		member := domain.ProjectMember{UID: uid, Username: user.Username, Email: user.Email, Role: role, EmailNotice: true}
		addMembers = append(addMembers, member)
		addResp = append(addResp, projectMemberLite(member))
	}
	if len(addMembers) > 0 {
		if err := l.svcCtx.Projects.AddMembers(l.ctx, req.Id, addMembers); err != nil {
			return nil, err
		}
	}
	return &types.ProjectOpResp{YapiResp: okResp(map[string]any{
		"result":        true,
		"add_members":   addResp,
		"exist_members": existResp,
		"no_members":    noMembers,
	})}, nil
}
