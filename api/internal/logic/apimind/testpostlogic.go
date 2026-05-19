package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TestPostLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 测试 POST 回显
func NewTestPostLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TestPostLogic {
	return &TestPostLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TestPostLogic) TestPost(req *types.Empty) (resp *types.YapiResp, err error) {
	out := okResp(nil)
	return &out, nil
}
