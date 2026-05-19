package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type InterUploadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 上传接口数据文件
func NewInterUploadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InterUploadLogic {
	return &InterUploadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *InterUploadLogic) InterUpload(req *types.InterfaceUploadReq) (resp *types.InterfaceOpResp, err error) {
	out := okResp(nil)

	return &types.InterfaceOpResp{YapiResp: out}, nil
}
