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
	if req.Id <= 0 || req.UserId <= 0 {
		return &types.ProjectOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}}, nil
	}
	if err := l.svcCtx.Projects.ChangeMemberEmailNotice(l.ctx, req.Id, req.UserId, true); err != nil {
		return nil, err
	}
	return &types.ProjectOpResp{YapiResp: okResp(true)}, nil
}
