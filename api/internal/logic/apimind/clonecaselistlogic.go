package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CloneCaseListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 克隆集合用例
func NewCloneCaseListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CloneCaseListLogic {
	return &CloneCaseListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CloneCaseListLogic) CloneCaseList(req *types.CloneCaseListReq) (resp *types.YapiResp, err error) {
	// todo: add your logic here and delete this line

	return
}
