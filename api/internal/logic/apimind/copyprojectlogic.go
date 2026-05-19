package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CopyProjectLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 复制项目
func NewCopyProjectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CopyProjectLogic {
	return &CopyProjectLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CopyProjectLogic) CopyProject(req *types.CopyProjectReq) (resp *types.CopyProjectResp, err error) {
	// todo: add your logic here and delete this line

	return
}
