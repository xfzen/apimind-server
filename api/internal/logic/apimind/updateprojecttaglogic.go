package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"go.mongodb.org/mongo-driver/bson"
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
	if req.Id <= 0 {
		return &types.ProjectOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "项目不存在", Data: nil}}, nil
	}
	if err := l.svcCtx.Projects.Update(l.ctx, req.Id, bson.M{"tag": domainProjectTags(req.Tag)}); err != nil {
		return nil, err
	}
	return &types.ProjectOpResp{YapiResp: okResp(true)}, nil
}
