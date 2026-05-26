package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	templatesvc "apimind/internal/service/template"

	"github.com/zeromicro/go-zero/core/logx"
)

type SearchTemplatesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 搜索模板
func NewSearchTemplatesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SearchTemplatesLogic {
	return &SearchTemplatesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SearchTemplatesLogic) SearchTemplates(req *types.TemplateListReq) (resp *types.TemplateListResp, err error) {
	docs, err := l.svcCtx.TemplateService.Search(l.ctx, templatesvc.ListInput{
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
