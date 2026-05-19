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
	col, err := l.svcCtx.Collections.Get(l.ctx, req.ColId)
	if err != nil {
		return nil, err
	}
	if col == nil {
		return &types.CaseEnvListResp{YapiResp: okResp([]types.EnvLite{}), Data: []types.EnvLite{}}, nil
	}
	envs, err := l.svcCtx.Projects.GetEnv(l.ctx, col.ProjectID)
	if err != nil {
		return nil, err
	}

	data := make([]types.EnvLite, 0, len(envs))
	for i, env := range envs {
		data = append(data, types.EnvLite{Id: int64(i + 1), Name: env.Name})
	}
	return &types.CaseEnvListResp{YapiResp: okResp(data), Data: data}, nil
}
