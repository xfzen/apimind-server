package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListGroupsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取分组列表
func NewListGroupsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListGroupsLogic {
	return &ListGroupsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListGroupsLogic) ListGroups(req *types.Empty, uid int64) (resp *types.GroupListResp, err error) {
	privateGroup, code, msg, err := l.svcCtx.GroupService.EnsurePrivateGroup(l.ctx, uid)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return &types.GroupListResp{
			YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: nil},
		}, nil
	}

	groups, err := l.svcCtx.GroupService.List(l.ctx)
	if err != nil {
		return nil, err
	}
	data := make([]types.GroupLite, 0, len(groups)+1)
	if privateGroup != nil {
		item := groupLite(*privateGroup)
		item.GroupName = "个人空间"
		item.Role = "owner"
		data = append(data, item)
	}
	for _, group := range groups {
		data = append(data, groupLite(group))
	}
	return &types.GroupListResp{
		YapiResp: okResp(data),
		Data:     data,
	}, nil
}
