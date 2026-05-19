package apimind

import (
	"context"
	"fmt"
	"time"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/domain"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddCaseListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 批量导入用例
func NewAddCaseListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddCaseListLogic {
	return &AddCaseListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddCaseListLogic) AddCaseList(req *types.AddCaseListReq) (resp *types.YapiResp, err error) {
	if req.ColId <= 0 || req.ProjectId <= 0 {
		return &types.YapiResp{Errcode: 400, Errmsg: "请求参数不完整", Data: nil}, nil
	}
	now := time.Now().Unix()
	created := make([]types.CaseLite, 0, len(req.InterfaceList))
	for _, interfaceID := range req.InterfaceList {
		if interfaceID <= 0 {
			continue
		}
		name := fmt.Sprintf("Interface-%d", interfaceID)
		iface, err := l.svcCtx.Interfaces.Get(l.ctx, interfaceID)
		if err != nil {
			return nil, err
		}
		if iface != nil && iface.Title != "" {
			name = iface.Title
		}
		item := &domain.InterfaceCase{
			CaseName:     name,
			CollectionID: req.ColId,
			ProjectID:    req.ProjectId,
			InterfaceID:  interfaceID,
			AddTime:      now,
			UpTime:       now,
		}
		if err := l.svcCtx.Cases.Create(l.ctx, item); err != nil {
			return nil, err
		}
		created = append(created, caseLite(*item))
	}

	out := okResp(created)
	return &out, nil
}
