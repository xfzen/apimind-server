package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddCaseListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 批量导入用例
func NewAddCaseListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddCaseListLogic {
	return &AddCaseListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddCaseListLogic) AddCaseList(req *types.AddCaseListReq) (resp *types.YapiResp, err error) {
	// todo: add your logic here and delete this line

	return
}
