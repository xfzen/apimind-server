package apimind

import (
	"context"
	"strings"
	"time"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"go.mongodb.org/mongo-driver/bson"
)

type UpdateColLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新集合
func NewUpdateColLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateColLogic {
	return &UpdateColLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateColLogic) UpdateCol(req *types.UpColReq) (resp *types.YapiResp, err error) {
	if req.ColId <= 0 || strings.TrimSpace(req.Name) == "" {
		return &types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}, nil
	}

	updates := bson.M{
		"name":    strings.TrimSpace(req.Name),
		"desc":    req.Desc,
		"up_time": time.Now().Unix(),
	}
	if err := l.svcCtx.Collections.Update(l.ctx, req.ColId, updates); err != nil {
		return nil, err
	}
	out := okResp(true)
	return &out, nil
}
