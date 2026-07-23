package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"go.mongodb.org/mongo-driver/bson"
)

type UpsetProjectLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 修改项目头像/设置
func NewUpsetProjectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsetProjectLogic {
	return &UpsetProjectLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpsetProjectLogic) UpsetProject(req *types.UpsetProjectReq) (resp *types.ProjectOpResp, err error) {
	if req.Id <= 0 {
		return &types.ProjectOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "项目不存在", Data: nil}}, nil
	}
	updates := bson.M{}
	if req.Avatar != "" {
		updates["icon"] = req.Avatar
	}
	if err := l.svcCtx.Projects.Update(l.ctx, req.Id, updates); err != nil {
		return nil, err
	}
	return &types.ProjectOpResp{YapiResp: okResp(true)}, nil
}
