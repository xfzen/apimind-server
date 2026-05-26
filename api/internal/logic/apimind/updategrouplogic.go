package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateGroupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改分组信息
func NewUpdateGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateGroupLogic {
	return &UpdateGroupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateGroupLogic) UpdateGroup(req *types.GroupChangeReq) (resp *types.GroupOpResp, err error) {
	if blocked, guardResp, err := rejectSystemWorkspaceWrite(l.ctx, l.svcCtx.Groups, req.Id); err != nil {
		return nil, err
	} else if blocked {
		return &types.GroupOpResp{YapiResp: guardResp}, nil
	}
	name := req.Name
	if name == "" {
		name = req.GroupName
	}
	desc := req.Desc
	if desc == "" {
		desc = req.GroupDesc
	}
	code, msg, err := l.svcCtx.GroupService.Update(l.ctx, req.Id, name, desc)
	if err != nil {
		return nil, err
	}
	return &types.GroupOpResp{YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}}, nil
}
