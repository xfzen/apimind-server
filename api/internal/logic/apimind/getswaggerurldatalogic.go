package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetSwaggerUrlDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 根据 Swagger URL 获取数据
func NewGetSwaggerUrlDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSwaggerUrlDataLogic {
	return &GetSwaggerUrlDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetSwaggerUrlDataLogic) GetSwaggerUrlData(req *types.SwaggerUrlReq) (resp *types.SwaggerUrlResp, err error) {
	// todo: add your logic here and delete this line

	return
}
