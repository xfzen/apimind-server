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
	// todo: add your logic here and delete this line

	return
}
