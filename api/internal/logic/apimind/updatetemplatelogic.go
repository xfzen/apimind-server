package apimind

import (
	"context"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	templatesvc "apimind/internal/service/template"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateTemplateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新模板
func NewUpdateTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateTemplateLogic {
	return &UpdateTemplateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateTemplateLogic) UpdateTemplate(req *types.TemplateUpdateReq) (resp *types.TemplateGetResp, err error) {
	return l.UpdateTemplateWithActor(req, 0)
}

func (l *UpdateTemplateLogic) UpdateTemplateWithActor(req *types.TemplateUpdateReq, actorUID int64) (resp *types.TemplateGetResp, err error) {
	doc, err := l.svcCtx.TemplateService.Update(l.ctx, templatesvc.UpdateInput{
		ActorUID:      actorUID,
		Key:           req.Key,
		Title:         req.Title,
		Description:   req.Description,
		Markdown:      req.Markdown,
		ChangeReason:  req.ChangeReason,
		ChangeSummary: req.ChangeSummary,
	})
	if err != nil {
		return &types.TemplateGetResp{YapiResp: templateErrorResp(err)}, nil
	}
	data := templateDocumentDTO(doc)
	return &types.TemplateGetResp{YapiResp: okResp(data), Data: data}, nil
}
