package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateCaseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新用例
func NewUpdateCaseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateCaseLogic {
	return &UpdateCaseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateCaseLogic) UpdateCase(req *types.UpCaseReq) (resp *types.YapiResp, err error) {
	// todo: add your logic here and delete this line

	return
}
