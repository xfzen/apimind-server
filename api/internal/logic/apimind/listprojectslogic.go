package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListProjectsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取分组下项目列表
func NewListProjectsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListProjectsLogic {
	return &ListProjectsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListProjectsLogic) ListProjects(req *types.ProjectListReq) (resp *types.ProjectListResp, err error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	limit := req.PageSize
	if limit <= 0 {
		limit = 20
	}
	projects, err := l.svcCtx.Projects.ListByGroupWithPaging(l.ctx, req.GroupId, page, limit)
	if err != nil {
		return nil, err
	}
	total, err := l.svcCtx.Projects.CountByGroup(l.ctx, req.GroupId)
	if err != nil {
		return nil, err
	}
	list := make([]types.ProjectLite, 0, len(projects))
	for _, project := range projects {
		list = append(list, projectLite(project))
	}
	data := types.PageRespProjectLite{List: list, Total: total}
	return &types.ProjectListResp{
		YapiResp: okResp(data),
		Data:     data,
	}, nil
}
