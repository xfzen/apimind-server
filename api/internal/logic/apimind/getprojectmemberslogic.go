package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProjectMembersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取项目成员列表
func NewGetProjectMembersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProjectMembersLogic {
	return &GetProjectMembersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetProjectMembersLogic) GetProjectMembers(req *types.MemberListReq) (resp *types.MemberListResp, err error) {
	project, err := l.svcCtx.Projects.Get(l.ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return &types.MemberListResp{YapiResp: types.YapiResp{Errcode: 404, Errmsg: "项目不存在", Data: nil}}, nil
	}
	list := make([]types.MemberLite, 0, len(project.Members))
	for _, item := range project.Members {
		list = append(list, projectMemberLite(item))
	}
	return &types.MemberListResp{YapiResp: okResp(list), Data: list}, nil
}
