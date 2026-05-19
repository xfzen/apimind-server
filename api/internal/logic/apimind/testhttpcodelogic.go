package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TestHttpCodeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 测试 HTTP 状态码
func NewTestHttpCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TestHttpCodeLogic {
	return &TestHttpCodeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TestHttpCodeLogic) TestHttpCode(req *types.TestHttpCodeReq) (resp *types.YapiResp, err error) {
	out := okResp(nil)
	return &out, nil
}
