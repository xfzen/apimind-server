package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type FinishStudyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 完成学习引导
func NewFinishStudyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FinishStudyLogic {
	return &FinishStudyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *FinishStudyLogic) FinishStudy(req *types.Empty) (resp *types.FinishStudyResp, err error) {
	// todo: add your logic here and delete this line

	return
}
