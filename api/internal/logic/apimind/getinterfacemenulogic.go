package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetInterfaceMenuLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取接口菜单树
func NewGetInterfaceMenuLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetInterfaceMenuLogic {
	return &GetInterfaceMenuLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetInterfaceMenuLogic) GetInterfaceMenu(req *types.InterfaceMenuReq) (resp *types.InterfaceMenuResp, err error) {
	projectID := req.ProjectId
	if projectID == 0 {
		projectID = parseInt64String(req.ProjectIdLegacy)
	}
	menu, err := l.svcCtx.InterfaceService.ListMenu(l.ctx, projectID)
	if err != nil {
		return nil, err
	}
	data := make([]types.InterfaceMenuItem, 0, len(menu))
	for _, item := range menu {
		data = append(data, types.InterfaceMenuItem{
			Id:        item.Category.ID,
			Name:      item.Category.Name,
			Desc:      item.Category.Desc,
			ProjectId: item.Category.ProjectID,
			Index:     item.Category.Index,
			List:      interfaceList(item.Interfaces),
		})
	}
	return &types.InterfaceMenuResp{YapiResp: okResp(data), Data: data}, nil
}
