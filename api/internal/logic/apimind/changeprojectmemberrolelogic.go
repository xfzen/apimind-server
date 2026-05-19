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
	if req.Id <= 0 || req.UserId <= 0 || req.Role == "" {
		return &types.ProjectOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}}, nil
	}
	if err := l.svcCtx.Projects.ChangeMemberRole(l.ctx, req.Id, req.UserId, req.Role); err != nil {
		return nil, err
	}
	return &types.ProjectOpResp{YapiResp: okResp(true)}, nil
}
