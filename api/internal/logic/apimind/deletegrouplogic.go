package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteGroupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除分组
func NewDeleteGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteGroupLogic {
	return &DeleteGroupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteGroupLogic) DeleteGroup(req *types.GroupDelReq) (resp *types.GroupOpResp, err error) {
	if blocked, guardResp, err := rejectSystemWorkspaceWrite(l.ctx, l.svcCtx.Groups, req.Id); err != nil {
		return nil, err
	} else if blocked {
		return &types.GroupOpResp{YapiResp: guardResp}, nil
	}
	code, msg, err := l.svcCtx.GroupService.Delete(l.ctx, req.Id)
	if err != nil {
		return nil, err
	}
	return &types.GroupOpResp{YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}}, nil
}
