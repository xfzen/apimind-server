package apimind

import (
	"context"
	"encoding/json"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/domain"

	"github.com/zeromicro/go-zero/core/logx"
	"go.mongodb.org/mongo-driver/bson"
)

type UpdateEnvLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新项目环境配置
func NewUpdateEnvLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateEnvLogic {
	return &UpdateEnvLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateEnvLogic) UpdateEnv(req *types.UpdateEnvReq) (resp *types.UpdateEnvResp, err error) {
	if req.Id <= 0 {
		return &types.UpdateEnvResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "项目不存在", Data: nil}}, nil
	}
	var env []domain.ProjectEnv
	if req.Env != "" {
		if err := json.Unmarshal([]byte(req.Env), &env); err != nil {
			return &types.UpdateEnvResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: err.Error(), Data: nil}}, nil
		}
	}
	if err := l.svcCtx.Projects.Update(l.ctx, req.Id, bson.M{"env": env}); err != nil {
		return nil, err
	}
	return &types.UpdateEnvResp{YapiResp: okResp(true)}, nil
}
