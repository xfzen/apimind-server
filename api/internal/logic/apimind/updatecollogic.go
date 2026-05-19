package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateColLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新集合
func NewUpdateColLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateColLogic {
	return &UpdateColLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateColLogic) UpdateCol(req *types.UpColReq) (resp *types.YapiResp, err error) {
	// todo: add your logic here and delete this line

	return
}
