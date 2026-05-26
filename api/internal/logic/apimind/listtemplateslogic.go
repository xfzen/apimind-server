package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	templatesvc "apimind/internal/service/template"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListTemplatesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取模板列表
func NewListTemplatesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTemplatesLogic {
	return &ListTemplatesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListTemplatesLogic) ListTemplates(req *types.TemplateListReq) (resp *types.TemplateListResp, err error) {
	docs, err := l.svcCtx.TemplateService.List(l.ctx, templatesvc.ListInput{
		Category:  req.Category,
		AssetType: req.AssetType,
		Keyword:   req.Keyword,
		Limit:     req.Limit,
	})
	if err != nil {
		return &types.TemplateListResp{YapiResp: templateErrorResp(err)}, nil
	}
	data := make([]types.TemplateDocument, 0, len(docs))
	for _, doc := range docs {
		data = append(data, templateDocumentDTO(doc))
	}
	return &types.TemplateListResp{YapiResp: okResp(data), Data: data}, nil
}
