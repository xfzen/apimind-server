package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateColIndexLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新集合顺序
func NewUpdateColIndexLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateColIndexLogic {
	return &UpdateColIndexLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateColIndexLogic) UpdateColIndex(req *types.ColReorderReq) (resp *types.YapiResp, err error) {
	items, err := parseReorderData(req.Data)
	if err != nil {
		return &types.YapiResp{Errcode: 400, Errmsg: err.Error(), Data: nil}, nil
	}
	for _, item := range items {
		if err := l.svcCtx.Collections.UpdateIndex(l.ctx, item.ID, item.Index); err != nil {
			return nil, err
		}
	}

	out := okResp(true)
	return &out, nil
}
