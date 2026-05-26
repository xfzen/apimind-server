package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteInterfaceCatLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除接口分类
func NewDeleteInterfaceCatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteInterfaceCatLogic {
	return &DeleteInterfaceCatLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteInterfaceCatLogic) DeleteInterfaceCat(req *types.InterfaceCatDelReq) (resp *types.InterfaceOpResp, err error) {
	if blocked, guardResp, err := rejectTemplateCategoryWrite(l.ctx, l.svcCtx.Categories, l.svcCtx.Projects, req.Catid); err != nil {
		return nil, err
	} else if blocked {
		return &types.InterfaceOpResp{YapiResp: guardResp}, nil
	}
	code, msg, err := l.svcCtx.InterfaceService.DeleteCategory(l.ctx, req.Catid)
	if err != nil {
		return nil, err
	}
	return &types.InterfaceOpResp{YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}}, nil
}
