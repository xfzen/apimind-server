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

func (l *ListGroupsLogic) ListGroups(req *types.Empty) (resp *types.GroupListResp, err error) {
	groups, err := l.svcCtx.Groups.ListPublic(l.ctx)
	if err != nil {
		return nil, err
	}
	data := make([]types.GroupLite, 0, len(groups))
	for _, group := range groups {
		data = append(data, groupLite(group))
	}
	return &types.GroupListResp{
		YapiResp: okResp(data),
		Data:     data,
	}, nil
}
