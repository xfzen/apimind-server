package apimind

import (
	"context"
	"time"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CloneCaseListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 克隆集合用例
func NewCloneCaseListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CloneCaseListLogic {
	return &CloneCaseListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CloneCaseListLogic) CloneCaseList(req *types.CloneCaseListReq) (resp *types.YapiResp, err error) {
	if req.ColId <= 0 || req.NewColId <= 0 {
		return &types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}, nil
	}
	cases, err := l.svcCtx.Cases.ListByCollection(l.ctx, req.ColId, nil)
	if err != nil {
		return nil, err
	}

	now := time.Now().Unix()
	created := make([]types.CaseLite, 0, len(cases))
	for _, item := range cases {
		copyItem := item
		copyItem.ID = 0
		copyItem.CollectionID = req.NewColId
		if req.ProjectId > 0 {
			copyItem.ProjectID = req.ProjectId
		}
		copyItem.AddTime = now
		copyItem.UpTime = now
		if err := l.svcCtx.Cases.Create(l.ctx, &copyItem); err != nil {
			return nil, err
		}
		created = append(created, caseLite(copyItem))
	}
	out := okResp(created)
	return &out, nil
}
