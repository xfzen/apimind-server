package apimind

import (
	"context"
	"strings"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SearchUsersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 查询用户
func NewSearchUsersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SearchUsersLogic {
	return &SearchUsersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SearchUsersLogic) SearchUsers(req *types.UserSearchReq) (resp *types.UserSearchResp, err error) {
	q := strings.TrimSpace(req.Q)
	if q == "" {
		return &types.UserSearchResp{
			YapiResp: types.YapiResp{Errcode: 400, Errmsg: "No keyword.", Data: nil},
		}, nil
	}
	users, err := l.svcCtx.Users.Search(l.ctx, q, 10)
	if err != nil {
		return nil, err
	}
	list := make([]types.UserLite, 0, len(users))
	for _, item := range users {
		list = append(list, userLite(item))
	}
	return &types.UserSearchResp{YapiResp: okResp(list), Data: list}, nil
}
