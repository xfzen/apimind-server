package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpsetProjectLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改项目头像/设置
func NewUpsetProjectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsetProjectLogic {
	return &UpsetProjectLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpsetProjectLogic) UpsetProject(req *types.UpsetProjectReq) (resp *types.ProjectOpResp, err error) {
	// todo: add your logic here and delete this line

	return
}
