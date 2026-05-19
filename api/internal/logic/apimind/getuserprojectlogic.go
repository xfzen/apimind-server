package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserProjectLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 根据 group/project/interface 初始化用户项目上下文
func NewGetUserProjectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserProjectLogic {
	return &GetUserProjectLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserProjectLogic) GetUserProject(req *types.UserProjectReq) (resp *types.UserProjectResp, err error) {
	result := map[string]any{}
	id := req.Id
	switch req.Type {
	case "interface":
		iface, err := l.svcCtx.Interfaces.Get(l.ctx, id)
		if err != nil {
			return nil, err
		}
		if iface != nil {
			result["interface"] = iface
			id = iface.ProjectID
		}
		fallthrough
	case "project":
		project, err := l.svcCtx.Projects.Get(l.ctx, id)
		if err != nil {
			return nil, err
		}
		if project != nil {
			result["project"] = project
			id = project.GroupID
		}
		fallthrough
	case "group":
		group, err := l.svcCtx.Groups.Get(l.ctx, id)
		if err != nil {
			return nil, err
		}
		if group != nil {
			result["group"] = group
		}
	default:
		return &types.UserProjectResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "type不能为空", Data: result}, Data: result}, nil
	}
	return &types.UserProjectResp{YapiResp: okResp(result), Data: result}, nil
}
