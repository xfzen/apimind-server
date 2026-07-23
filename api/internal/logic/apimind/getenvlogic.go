package apimind

import (
	"context"
	"encoding/json"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetEnvLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取项目环境配置
func NewGetEnvLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetEnvLogic {
	return &GetEnvLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetEnvLogic) GetEnv(req *types.GetEnvReq) (resp *types.GetEnvResp, err error) {
	env, err := l.svcCtx.Projects.GetEnv(l.ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(env)
	if err != nil {
		return nil, err
	}
	data := string(payload)
	return &types.GetEnvResp{YapiResp: okResp(data), Data: data}, nil
}
