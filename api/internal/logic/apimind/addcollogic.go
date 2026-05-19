package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddColLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建集合
func NewAddColLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddColLogic {
	return &AddColLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddColLogic) AddCol(req *types.AddColReq) (resp *types.YapiResp, err error) {
	// todo: add your logic here and delete this line

	return
}
