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
	if req.GroupId <= 0 || req.UserId <= 0 {
		return &types.GroupOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}}, nil
	}
	if err := l.svcCtx.Groups.RemoveMember(l.ctx, req.GroupId, req.UserId); err != nil {
		return nil, err
	}
	return &types.GroupOpResp{YapiResp: okResp(true)}, nil
}
