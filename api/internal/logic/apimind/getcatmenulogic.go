package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCatMenuLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取接口分类列表
func NewGetCatMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCatMenuLogic {
	return &GetCatMenuLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCatMenuLogic) GetCatMenu(req *types.GetCatMenuReq) (resp *types.GetCatMenuResp, err error) {
	if req.ProjectId <= 0 {
		return &types.GetCatMenuResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "项目id不能为空", Data: nil}}, nil
	}
	cats, err := l.svcCtx.Categories.ListByProject(l.ctx, req.ProjectId)
	if err != nil {
		return nil, err
	}

	data := make([]types.InterfaceCategoryLite, 0, len(cats))
	for _, cat := range cats {
		data = append(data, interfaceCategoryLite(cat))
	}
	return &types.GetCatMenuResp{YapiResp: okResp(data), Data: data}, nil
}
