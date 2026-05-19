package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddCaseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 新增用例
func NewAddCaseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddCaseLogic {
	return &AddCaseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddCaseLogic) AddCase(req *types.AddCaseReq) (resp *types.YapiResp, err error) {
	// todo: add your logic here and delete this line

	return
}
