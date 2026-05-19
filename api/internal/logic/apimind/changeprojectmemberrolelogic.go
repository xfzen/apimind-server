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
	// todo: add your logic here and delete this line

	return
}
