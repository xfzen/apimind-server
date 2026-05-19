package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TestPatchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 测试 PATCH 回显
func NewTestPatchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TestPatchLogic {
	return &TestPatchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TestPatchLogic) TestPatch(req *types.Empty) (resp *types.YapiResp, err error) {
	out := okResp(nil)
	return &out, nil
}
