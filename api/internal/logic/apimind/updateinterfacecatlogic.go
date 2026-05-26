package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/contract"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateInterfaceCatLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新接口分类
func NewUpdateInterfaceCatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateInterfaceCatLogic {
	return &UpdateInterfaceCatLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateInterfaceCatLogic) UpdateInterfaceCat(req *types.InterfaceCatChangeReq) (resp *types.InterfaceOpResp, err error) {
	if blocked, guardResp, err := rejectTemplateCategoryWrite(l.ctx, l.svcCtx.Categories, l.svcCtx.Projects, req.Catid); err != nil {
		return nil, err
	} else if blocked {
		return &types.InterfaceOpResp{YapiResp: guardResp}, nil
	}
	_, err = l.svcCtx.ContractService.UpdateGroup(l.ctx, manualContractContext(), contract.UpdateGroupInput{
		ID:   req.Catid,
		Name: req.Name,
		Desc: req.Desc,
	}, manualChangeMeta("update interface category"))
	if err != nil {
		if resp := contractErrResp(err); resp != nil {
			return &types.InterfaceOpResp{YapiResp: *resp}, nil
		}
		return nil, err
	}
	return &types.InterfaceOpResp{YapiResp: types.YapiResp{Errcode: 0, Errmsg: "成功！", Data: nil}}, nil
}
