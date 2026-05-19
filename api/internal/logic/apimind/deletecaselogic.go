package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteCaseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除用例
func NewDeleteCaseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteCaseLogic {
	return &DeleteCaseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteCaseLogic) DeleteCase(req *types.DelCaseReq) (resp *types.YapiResp, err error) {
	// todo: add your logic here and delete this line

	return
}
