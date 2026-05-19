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
	if req.Id <= 0 || req.UserId <= 0 {
		return &types.ProjectOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}}, nil
	}
	if err := l.svcCtx.Projects.RemoveMember(l.ctx, req.Id, req.UserId); err != nil {
		return nil, err
	}
	return &types.ProjectOpResp{YapiResp: okResp(true)}, nil
}
