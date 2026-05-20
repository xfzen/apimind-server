package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	exportsvc "apimind/internal/service/export"

	"github.com/zeromicro/go-zero/core/logx"
)

type ExportFullPluginDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// ExportFullPluginData returns the JSON shape produced by yapi-plugin-gen-services.
func NewExportFullPluginDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ExportFullPluginDataLogic {
	return &ExportFullPluginDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ExportFullPluginDataLogic) ExportFullPluginData(req *types.OpenPluginExportFullReq) (any, int64, string, error) {
	if req.Pid <= 0 {
		return nil, 200, "pid 不为空", nil
	}
	if req.Type != "" && req.Type != "json" {
		return nil, 400, "仅支持 json 导出", nil
	}
	projectID, invalid, err := openProjectID(l.ctx, l.svcCtx, req.Token)
	if err != nil {
		return nil, 0, "", err
	}
	if invalid != nil {
		return nil, invalid.Errcode, invalid.Errmsg, nil
	}
	if projectID != req.Pid {
		return nil, 40022, "token 验证失败", nil
	}
	return newExportService(l.svcCtx).FullPathJSON(l.ctx, req.Pid, req.Status)
}

func ExportPluginData(ctx context.Context, svcCtx *svc.ServiceContext, req *types.PluginExportReq) (*exportsvc.File, int64, string, error) {
	projectID, code, msg, err := resolvePluginExportProjectID(ctx, svcCtx, req.Pid, req.Token)
	if err != nil || code != 0 {
		return nil, code, msg, err
	}
	return newExportService(svcCtx).DataExport(ctx, projectID, req.Type, req.Status, req.IsWiki)
}

func ExportSwaggerPluginData(ctx context.Context, svcCtx *svc.ServiceContext, req *types.PluginExportReq) (*exportsvc.File, int64, string, error) {
	if req.Type != "" && req.Type != "OpenAPIV2" {
		return nil, 400, "type 无效参数", nil
	}
	projectID, code, msg, err := resolvePluginExportProjectID(ctx, svcCtx, req.Pid, req.Token)
	if err != nil || code != 0 {
		return nil, code, msg, err
	}
	return newExportService(svcCtx).SwaggerV2(ctx, projectID, req.Status)
}

func resolvePluginExportProjectID(ctx context.Context, svcCtx *svc.ServiceContext, pid int64, token string) (int64, int64, string, error) {
	if pid <= 0 {
		return 0, 200, "pid 不为空", nil
	}
	if token == "" {
		return pid, 0, "成功！", nil
	}
	projectID, invalid, err := openProjectID(ctx, svcCtx, token)
	if err != nil {
		return 0, 0, "", err
	}
	if invalid != nil {
		return 0, invalid.Errcode, invalid.Errmsg, nil
	}
	return projectID, 0, "成功！", nil
}

func newExportService(svcCtx *svc.ServiceContext) *exportsvc.Service {
	return exportsvc.NewService(svcCtx.Projects, svcCtx.Categories, svcCtx.Interfaces, svcCtx.Wikis)
}
