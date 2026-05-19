package apimind

import (
	"context"
	"strings"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"go.mongodb.org/mongo-driver/bson"
)

type SaveImportDataLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 导入接口数据
func NewSaveImportDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveImportDataLogic {
	return &SaveImportDataLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveImportDataLogic) SaveImportData(req *types.InterfaceImportReq) (resp *types.InterfaceOpResp, err error) {
	if req.ProjectId <= 0 || strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Path) == "" {
		return &types.InterfaceOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "项目、接口名称或路径不能为空", Data: nil}}, nil
	}
	if !strings.HasPrefix(strings.TrimSpace(req.Path), "/") {
		return &types.InterfaceOpResp{YapiResp: types.YapiResp{Errcode: 400, Errmsg: "path第一位必需为 /", Data: nil}}, nil
	}
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = "GET"
	}
	req.Method = method
	if req.Catid <= 0 {
		cats, err := l.svcCtx.Categories.ListByProject(l.ctx, req.ProjectId)
		if err != nil {
			return nil, err
		}
		if len(cats) > 0 {
			req.Catid = cats[0].ID
		}
	}

	existing, err := l.svcCtx.Interfaces.FindByPath(l.ctx, req.ProjectId, strings.TrimSpace(req.Path), method, bson.M{"_id": 1})
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		fields := interfaceSaveFields(req)
		for _, item := range existing {
			if err := l.svcCtx.Interfaces.Update(l.ctx, item.ID, fields); err != nil {
				return nil, err
			}
		}
		return &types.InterfaceOpResp{YapiResp: okResp(interfaceList(existing))}, nil
	}

	item := interfaceFromSaveReq(req)
	if err := l.svcCtx.Interfaces.Create(l.ctx, &item); err != nil {
		return nil, err
	}
	return &types.InterfaceOpResp{YapiResp: okResp(interfaceLite(item))}, nil
}
