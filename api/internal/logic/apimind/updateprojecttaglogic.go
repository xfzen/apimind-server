package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateProjectTagLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新项目标签
func NewUpdateProjectTagLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateProjectTagLogic {
	return &UpdateProjectTagLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateProjectTagLogic) UpdateProjectTag(req *types.UpdateProjectReq) (resp *types.ProjectOpResp, err error) {
	// todo: add your logic here and delete this line

	return
}
