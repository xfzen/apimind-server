package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateColIndexLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新集合顺序
func NewUpdateColIndexLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateColIndexLogic {
	return &UpdateColIndexLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateColIndexLogic) UpdateColIndex(req *types.ColReorderReq) (resp *types.YapiResp, err error) {
	// todo: add your logic here and delete this line

	return
}
