package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateCaseIndexLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新用例顺序
func NewUpdateCaseIndexLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateCaseIndexLogic {
	return &UpdateCaseIndexLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateCaseIndexLogic) UpdateCaseIndex(req *types.ColReorderReq) (resp *types.YapiResp, err error) {
	items, err := parseReorderData(req.Data)
	if err != nil {
		return &types.YapiResp{Errcode: 400, Errmsg: err.Error(), Data: nil}, nil
	}
	for _, item := range items {
		if err := l.svcCtx.Cases.UpdateIndex(l.ctx, item.ID, item.Index); err != nil {
			return nil, err
		}
	}

	out := okResp(true)
	return &out, nil
}
