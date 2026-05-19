package apimind

import (
	"context"
	"math"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListUsersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 用户列表
func NewListUsersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListUsersLogic {
	return &ListUsersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListUsersLogic) ListUsers(req *types.UserListReq) (resp *types.UserListResp, err error) {
	page, limit := pageReq(req.Page, req.Limit)
	users, err := l.svcCtx.Users.ListWithPaging(l.ctx, page, limit)
	if err != nil {
		return nil, err
	}
	count, err := l.svcCtx.Users.Count(l.ctx)
	if err != nil {
		return nil, err
	}
	list := make([]types.UserLite, 0, len(users))
	for _, item := range users {
		list = append(list, userLite(item))
	}
	totalPages := int64(math.Ceil(float64(count) / float64(limit)))
	data := types.PageRespUserLite{Count: count, List: list, Total: totalPages}
	return &types.UserListResp{YapiResp: okResp(data), Data: data}, nil
}
