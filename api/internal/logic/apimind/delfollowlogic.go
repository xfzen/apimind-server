package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DelFollowLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除关注
func NewDelFollowLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DelFollowLogic {
	return &DelFollowLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DelFollowLogic) DelFollow(req *types.FollowOpReq) (resp *types.FollowOpResp, err error) {
	if req.ProjectId <= 0 {
		return &types.FollowOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "projectId不能为空", Data: nil}}, nil
	}
	if err := l.svcCtx.Follows.Delete(l.ctx, req.ProjectId, req.Uid); err != nil {
		return nil, err
	}

	return &types.FollowOpResp{YapiResp: okResp(true)}, nil
}
