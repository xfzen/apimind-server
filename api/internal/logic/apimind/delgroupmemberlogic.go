package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DelGroupMemberLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除分组成员
func NewDelGroupMemberLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DelGroupMemberLogic {
	return &DelGroupMemberLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DelGroupMemberLogic) DelGroupMember(req *types.GroupMemberReq) (resp *types.GroupOpResp, err error) {
	// todo: add your logic here and delete this line

	return
}
