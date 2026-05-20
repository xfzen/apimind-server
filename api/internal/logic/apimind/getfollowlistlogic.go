package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetFollowListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取关注列表
func NewGetFollowListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFollowListLogic {
	return &GetFollowListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetFollowListLogic) GetFollowList(req *types.FollowListReq) (resp *types.FollowListResp, err error) {
	follows, err := l.svcCtx.Follows.List(l.ctx, req.Uid)
	if err != nil {
		return nil, err
	}

	data := make([]types.FollowItem, 0, len(follows))
	for _, follow := range follows {
		data = append(data, types.FollowItem{
			Id:          follow.ProjectID,
			ProjectId:   follow.ProjectID,
			Name:        follow.ProjectName,
			ProjectName: follow.ProjectName,
			Icon:        follow.Icon,
			Color:       follow.Color,
		})
	}
	payload := types.FollowListData{List: data}
	return &types.FollowListResp{YapiResp: okResp(payload), Data: payload}, nil
}
