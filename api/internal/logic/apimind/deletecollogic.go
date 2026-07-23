package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteColLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除集合
func NewDeleteColLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteColLogic {
	return &DeleteColLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteColLogic) DeleteCol(req *types.DelColReq) (resp *types.YapiResp, err error) {
	if req.ColId <= 0 {
		return &types.YapiResp{Errcode: 400, Errmsg: "colId不能为空", Data: nil}, nil
	}
	if err := l.svcCtx.Cases.SoftDeleteByCollection(l.ctx, req.ColId); err != nil {
		return nil, err
	}
	if err := l.svcCtx.Collections.SoftDelete(l.ctx, req.ColId); err != nil {
		return nil, err
	}

	out := okResp(true)
	return &out, nil
}
