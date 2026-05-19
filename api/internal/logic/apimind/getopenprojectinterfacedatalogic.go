package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetOpenProjectInterfaceDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// OpenAPI 获取项目接口数据
func NewGetOpenProjectInterfaceDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetOpenProjectInterfaceDataLogic {
	return &GetOpenProjectInterfaceDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetOpenProjectInterfaceDataLogic) GetOpenProjectInterfaceData(req *types.OpenProjectInterfaceDataReq) (resp *types.YapiResp, err error) {
	projectID, invalid, err := openProjectID(l.ctx, l.svcCtx, req.Token)
	if err != nil || invalid != nil {
		return invalid, err
	}
	if req.Id > 0 {
		projectID = req.Id
	}
	project, err := l.svcCtx.Projects.Get(l.ctx, projectID)
	if err != nil {
		return nil, err
	}
	if project == nil {
		return &types.YapiResp{Errcode: 404, Errmsg: "项目不存在", Data: nil}, nil
	}
	cats, err := l.svcCtx.Categories.ListByProject(l.ctx, projectID)
	if err != nil {
		return nil, err
	}
	interfaces, err := l.svcCtx.Interfaces.ListByProject(l.ctx, projectID, nil)
	if err != nil {
		return nil, err
	}

	data := map[string]any{
		"project":   projectDetail(project),
		"cat":       cats,
		"interface": interfaces,
	}
	out := okResp(data)
	return &out, nil
}
