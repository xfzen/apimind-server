package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/contract"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddInterfaceCatLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 新增接口分类
func NewAddInterfaceCatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddInterfaceCatLogic {
	return &AddInterfaceCatLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddInterfaceCatLogic) AddInterfaceCat(req *types.InterfaceCatReq) (resp *types.InterfaceOpResp, err error) {
	projectID := req.ProjectId
	if projectID == 0 {
		projectID = parseFlexibleInt64(req.ProjectIdLegacy)
	}
	if blocked, guardResp, err := rejectTemplateProjectWrite(l.ctx, l.svcCtx.Projects, projectID); err != nil {
		return nil, err
	} else if blocked {
		return &types.InterfaceOpResp{YapiResp: guardResp}, nil
	}
	group, err := l.svcCtx.ContractService.CreateGroup(l.ctx, manualContractContext(), contract.CreateGroupInput{
		ProjectID: projectID,
		Name:      req.Name,
		Desc:      req.Desc,
	}, manualChangeMeta("create interface category "+req.Name))
	if err != nil {
		if resp := contractErrResp(err); resp != nil {
			return &types.InterfaceOpResp{YapiResp: *resp}, nil
		}
		return nil, err
	}
	return &types.InterfaceOpResp{YapiResp: types.YapiResp{Errcode: 0, Errmsg: "成功！", Data: domainCategoryFromContract(group)}}, nil
}
