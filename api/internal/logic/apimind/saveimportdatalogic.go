package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveImportDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 导入接口数据
func NewSaveImportDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveImportDataLogic {
	return &SaveImportDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveImportDataLogic) SaveImportData(req *types.InterfaceImportReq) (resp *types.InterfaceOpResp, err error) {
	// todo: add your logic here and delete this line

	return
}
