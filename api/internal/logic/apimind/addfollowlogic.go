package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/domain"

	"github.com/zeromicro/go-zero/core/logx"
	"go.mongodb.org/mongo-driver/bson"
)

type AddFollowLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 添加关注
func NewAddFollowLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddFollowLogic {
	return &AddFollowLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddFollowLogic) AddFollow(req *types.FollowOpReq) (resp *types.FollowOpResp, err error) {
	if req.ProjectId <= 0 {
		return &types.FollowOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "projectId不能为空", Data: nil}}, nil
	}
	project, err := l.svcCtx.Projects.Get(l.ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return &types.FollowOpResp{YapiResp: types.YapiResp{Errcode: 404, Errmsg: "项目不存在", Data: nil}}, nil
	}
	count, err := l.svcCtx.Follows.CountByProject(l.ctx, req.Uid, req.ProjectId)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		if err := l.svcCtx.Follows.UpdateByProject(l.ctx, req.Uid, req.ProjectId, bson.M{
			"projectname": project.Name,
			"icon":        project.Icon,
			"color":       project.Color,
		}); err != nil {
			return nil, err
		}
		return &types.FollowOpResp{YapiResp: okResp(true)}, nil
	}
	follow := &domain.Follow{
		UID:         req.Uid,
		ProjectID:   req.ProjectId,
		ProjectName: project.Name,
		Icon:        project.Icon,
		Color:       project.Color,
	}
	if err := l.svcCtx.Follows.Create(l.ctx, follow); err != nil {
		return nil, err
	}

	return &types.FollowOpResp{YapiResp: okResp(true)}, nil
}
