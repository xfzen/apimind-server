package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ChangeGroupMemberRoleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改分组成员角色
func NewChangeGroupMemberRoleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangeGroupMemberRoleLogic {
	return &ChangeGroupMemberRoleLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChangeGroupMemberRoleLogic) ChangeGroupMemberRole(req *types.GroupMemberChangeReq) (resp *types.GroupOpResp, err error) {
	// todo: add your logic here and delete this line

	return
}
