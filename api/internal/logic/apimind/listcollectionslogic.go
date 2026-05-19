package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCollectionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取集合列表
func NewListCollectionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCollectionsLogic {
	return &ListCollectionsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListCollectionsLogic) ListCollections(req *types.ColListReq) (resp *types.ColListResp, err error) {
	cols, err := l.svcCtx.Collections.ListByProject(l.ctx, req.ProjectId, nil)
	if err != nil {
		return nil, err
	}

	data := make([]types.ColLite, 0, len(cols))
	for _, col := range cols {
		data = append(data, colLite(col))
	}
	return &types.ColListResp{YapiResp: okResp(data), Data: data}, nil
}
