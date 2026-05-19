package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ChangeProjectMemberEmailNoticeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改项目成员邮件通知
func NewChangeProjectMemberEmailNoticeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChangeProjectMemberEmailNoticeLogic {
	return &ChangeProjectMemberEmailNoticeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ChangeProjectMemberEmailNoticeLogic) ChangeProjectMemberEmailNotice(req *types.MemberOpReq) (resp *types.ProjectOpResp, err error) {
	// todo: add your logic here and delete this line

	return
}
