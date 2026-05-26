package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	templatesvc "apimind/internal/service/template"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTemplateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取模板详情
func NewGetTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTemplateLogic {
	return &GetTemplateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTemplateLogic) GetTemplate(req *types.TemplateGetReq) (resp *types.TemplateGetResp, err error) {
	doc, err := l.svcCtx.TemplateService.Get(l.ctx, templatesvc.GetInput{Key: req.Key})
	if err != nil {
		return &types.TemplateGetResp{YapiResp: templateErrorResp(err)}, nil
	}
	data := templateDocumentDTO(doc)
	return &types.TemplateGetResp{YapiResp: okResp(data), Data: data}, nil
}
