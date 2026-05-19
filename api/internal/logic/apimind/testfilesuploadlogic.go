package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TestFilesUploadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 测试多文件上传
func NewTestFilesUploadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TestFilesUploadLogic {
	return &TestFilesUploadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TestFilesUploadLogic) TestFilesUpload(req *types.Empty) (resp *types.YapiResp, err error) {
	out := okResp(nil)
	return &out, nil
}
