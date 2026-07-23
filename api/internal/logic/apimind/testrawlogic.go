package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TestRawLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 测试 raw body
func NewTestRawLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TestRawLogic {
	return &TestRawLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TestRawLogic) TestRaw(req *types.Empty) (resp *types.YapiResp, err error) {
	out := okResp(nil)
	return &out, nil
}
