package apimind

import (
	"context"
	"strings"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListLogsByUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 增量更新动态列表
func NewListLogsByUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListLogsByUpdateLogic {
	return &ListLogsByUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListLogsByUpdateLogic) ListLogsByUpdate(req *types.ListByUpdateReq) (resp *types.ListByUpdateResp, err error) {
	if req.Typeid <= 0 {
		return &types.ListByUpdateResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "typeid不能为空", Data: nil}}, nil
	}
	logType := req.Type
	if logType == "" {
		logType = "project"
	}
	project, err := l.svcCtx.Projects.Get(l.ctx, req.Typeid)
	if err != nil {
		return nil, err
	}
	basePath := ""
	if project != nil {
		basePath = project.BasePath
	}

	data := make([]types.LogItem, 0)
	for _, api := range req.Apis {
		path := api.Path
		if basePath != "" && basePath != "/" && strings.HasPrefix(path, basePath) {
			path = strings.TrimPrefix(path, basePath)
			if path == "" {
				path = "/"
			}
		}
		method := strings.ToUpper(strings.TrimSpace(api.Method))
		if method == "" {
			method = "GET"
		}
		interfaces, err := l.svcCtx.Interfaces.FindByPath(l.ctx, req.Typeid, path, method, nil)
		if err != nil {
			return nil, err
		}
		for _, iface := range interfaces {
			id := iface.ID
			logs, err := l.svcCtx.Logs.ListLatestByCategory(l.ctx, req.Typeid, logType, &id)
			if err != nil {
				return nil, err
			}
			for _, item := range logs {
				data = append(data, logItem(item))
			}
		}
	}
	return &types.ListByUpdateResp{YapiResp: okResp(data), Data: data}, nil
}
