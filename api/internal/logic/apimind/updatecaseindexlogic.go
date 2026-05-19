package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateCaseIndexLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新用例顺序
func NewUpdateCaseIndexLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateCaseIndexLogic {
	return &UpdateCaseIndexLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateCaseIndexLogic) UpdateCaseIndex(req *types.ColReorderReq) (resp *types.YapiResp, err error) {
	// todo: add your logic here and delete this line

	return
}
