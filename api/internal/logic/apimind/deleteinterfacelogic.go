package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteInterfaceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除接口
func NewDeleteInterfaceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteInterfaceLogic {
	return &DeleteInterfaceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteInterfaceLogic) DeleteInterface(req *types.InterfaceDelReq) (resp *types.InterfaceOpResp, err error) {
	if blocked, guardResp, err := rejectTemplateInterfaceWrite(l.ctx, l.svcCtx.Interfaces, l.svcCtx.Projects, req.Id); err != nil {
		return nil, err
	} else if blocked {
		return &types.InterfaceOpResp{YapiResp: guardResp}, nil
	}
	code, msg, err := l.svcCtx.InterfaceService.Delete(l.ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if code == 0 {
		if err := l.svcCtx.AdvancedMocks.DeleteByInterface(l.ctx, req.Id); err != nil {
			return nil, err
		}
		if err := l.svcCtx.AdvancedMockCases.DeleteByInterface(l.ctx, req.Id); err != nil {
			return nil, err
		}
	}
	return &types.InterfaceOpResp{YapiResp: types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}}, nil
}
