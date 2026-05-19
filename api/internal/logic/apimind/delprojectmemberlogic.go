package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DelProjectMemberLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除项目成员
func NewDelProjectMemberLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DelProjectMemberLogic {
	return &DelProjectMemberLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DelProjectMemberLogic) DelProjectMember(req *types.MemberOpReq) (resp *types.ProjectOpResp, err error) {
	// todo: add your logic here and delete this line

	return
}
