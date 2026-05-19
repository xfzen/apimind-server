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
	page, limit := pageReq(req.Page, req.PageSize)
	if req.Limit != "" && req.Limit != "all" {
		if parsed := parseInt64String(req.Limit); parsed > 0 {
			limit = parsed
		}
	}
	groupID := req.GroupId
	if groupID == 0 {
		groupID = parseInt64String(req.GroupIdLegacy)
	}
	projects, total, err := l.svcCtx.ProjectService.List(l.ctx, groupID, page, limit)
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
