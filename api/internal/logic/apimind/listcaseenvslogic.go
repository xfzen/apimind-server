package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCaseEnvsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取集合环境列表
func NewListCaseEnvsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCaseEnvsLogic {
	return &ListCaseEnvsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListCaseEnvsLogic) ListCaseEnvs(req *types.CaseEnvListReq) (resp *types.CaseEnvListResp, err error) {
	cases, err := l.svcCtx.Cases.ListByCollection(l.ctx, req.ColId, nil)
	if err != nil {
		return nil, err
	}
	seen := make(map[int64]struct{}, len(cases))
	projectIDs := make([]int64, 0, len(cases))
	for _, item := range cases {
		if _, ok := seen[item.ProjectID]; ok {
			continue
		}
		seen[item.ProjectID] = struct{}{}
		projectIDs = append(projectIDs, item.ProjectID)
	}
	data := make([]types.CaseProjectEnv, 0, len(projectIDs))
	for _, projectID := range projectIDs {
		project, err := l.svcCtx.Projects.Get(l.ctx, projectID)
		if err != nil {
			return nil, err
		}
		if project == nil {
			continue
		}
		envs := make([]types.CaseProjectEnvItem, 0, len(project.Env))
		for idx, env := range project.Env {
			headers := make([]interface{}, 0, len(env.Header))
			for _, item := range env.Header {
				headers = append(headers, item)
			}
			globals := make([]types.CaseProjectEnvGlobal, 0, len(env.Global))
			for _, item := range env.Global {
				globals = append(globals, types.CaseProjectEnvGlobal{Name: item.Name, Value: item.Value})
			}
			envs = append(envs, types.CaseProjectEnvItem{
				Id:     int64(idx + 1),
				Name:   env.Name,
				Domain: env.Domain,
				Header: headers,
				Global: globals,
			})
		}
		data = append(data, types.CaseProjectEnv{Id: project.ID, Name: project.Name, Env: envs})
	}
	return &types.CaseEnvListResp{YapiResp: okResp(data), Data: data}, nil
}
