package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DownloadCrxLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 下载 cross-request 扩展
func NewDownloadCrxLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DownloadCrxLogic {
	return &DownloadCrxLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DownloadCrxLogic) DownloadCrx(req *types.Empty) (resp *types.Empty, err error) {
	return &types.Empty{}, nil
}
