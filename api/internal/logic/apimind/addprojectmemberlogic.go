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
	if req.Id <= 0 || req.UserId <= 0 {
		return &types.ProjectOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}}, nil
	}
	user, err := l.svcCtx.Users.FindByID(l.ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return &types.ProjectOpResp{YapiResp: types.YapiResp{Errcode: 404, Errmsg: "用户不存在", Data: nil}}, nil
	}
	count, err := l.svcCtx.Projects.CountMemberOccurrences(l.ctx, req.Id, req.UserId)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		role := req.Role
		if role == "" {
			role = "dev"
		}
		err = l.svcCtx.Projects.AddMembers(l.ctx, req.Id, []domain.ProjectMember{{
			UID: req.UserId, Username: user.Username, Email: user.Email, Role: role, EmailNotice: true,
		}})
		if err != nil {
			return nil, err
		}
	}
	return &types.ProjectOpResp{YapiResp: okResp(true)}, nil
}
