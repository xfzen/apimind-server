package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddGroupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建分组
func NewAddGroupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddGroupLogic {
	return &AddGroupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddGroupLogic) AddGroup(req *types.GroupAddReq) (resp *types.GroupOpResp, err error) {
	groupName := req.GroupName
	if groupName == "" {
		groupName = req.GroupNameLegacy
	}
	groupDesc := req.GroupDesc
	if groupDesc == "" {
		groupDesc = req.GroupDescLegacy
	}
	group, code, msg, err := l.svcCtx.GroupService.Add(l.ctx, groupName, groupDesc)
	if err != nil {
		return nil, err
	}
	return &types.GroupOpResp{YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: groupInfo(group)}}, nil
}
