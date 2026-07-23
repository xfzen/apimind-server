package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ChangeProjectMemberRoleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改项目成员角色
func NewChangeProjectMemberRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangeProjectMemberRoleLogic {
	return &ChangeProjectMemberRoleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChangeProjectMemberRoleLogic) ChangeProjectMemberRole(req *types.MemberOpReq) (resp *types.ProjectOpResp, err error) {
	memberUID := req.MemberUid
	if memberUID == 0 {
		memberUID = req.UserId
	}
	if req.Id <= 0 || memberUID <= 0 {
		return &types.ProjectOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}}, nil
	}
	count, err := l.svcCtx.Projects.CountMemberOccurrences(l.ctx, req.Id, memberUID)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return &types.ProjectOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "项目成员不存在", Data: nil}}, nil
	}
	if err := l.svcCtx.Projects.ChangeMemberRole(l.ctx, req.Id, memberUID, yapiMemberRole(req.Role)); err != nil {
		return nil, err
	}
	return &types.ProjectOpResp{YapiResp: okResp(true)}, nil
}
