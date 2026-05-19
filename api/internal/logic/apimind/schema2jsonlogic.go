package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type Schema2JsonLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// Schema 转示例 JSON
func NewSchema2JsonLogic(ctx context.Context, svcCtx *svc.ServiceContext) *Schema2JsonLogic {
	return &Schema2JsonLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *Schema2JsonLogic) Schema2Json(req *types.Schema2JsonReq) (resp *types.Schema2JsonResp, err error) {
	// todo: add your logic here and delete this line

	return
}
