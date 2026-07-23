package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	templatesvc "apimind/internal/service/template"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListTemplateProjectsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取模板项目列表
func NewListTemplateProjectsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTemplateProjectsLogic {
	return &ListTemplateProjectsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListTemplateProjectsLogic) ListTemplateProjects(req *types.Empty) (resp *types.TemplateProjectsResp, err error) {
	projects, err := l.svcCtx.TemplateService.ListProjects(l.ctx, templatesvc.ListProjectsInput{})
	if err != nil {
		return &types.TemplateProjectsResp{YapiResp: templateErrorResp(err)}, nil
	}
	data := make([]types.TemplateProject, 0, len(projects))
	for _, project := range projects {
		data = append(data, templateProjectDTO(project))
	}
	return &types.TemplateProjectsResp{YapiResp: okResp(data), Data: data}, nil
}
