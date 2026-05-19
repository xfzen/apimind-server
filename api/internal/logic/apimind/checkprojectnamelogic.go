package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CheckProjectNameLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 校验项目名
func NewCheckProjectNameLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckProjectNameLogic {
	return &CheckProjectNameLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CheckProjectNameLogic) CheckProjectName(req *types.CheckProjectNameReq) (resp *types.CheckProjectNameResp, err error) {
	// todo: add your logic here and delete this line

	return
}
