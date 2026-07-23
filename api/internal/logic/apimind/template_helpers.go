package apimind

import (
	"strings"

	"apimind/api/internal/types"
	templatesvc "apimind/internal/service/template"
)

func templateProjectDTO(p templatesvc.TemplateProject) types.TemplateProject {
	return types.TemplateProject{
		Id:          p.ID,
		Name:        p.Name,
		Workspace:   p.Workspace,
		WorkspaceId: p.WorkspaceID,
		Kind:        p.Kind,
		ProjectType: p.ProjectType,
		Source:      p.Source,
	}
}

func templateDocumentDTO(doc templatesvc.TemplateDocument) types.TemplateDocument {
	return types.TemplateDocument{
		Id:          doc.ID,
		Key:         doc.Key,
		Title:       doc.Title,
		Category:    doc.Category,
		CategoryId:  doc.CategoryID,
		AssetType:   doc.AssetType,
		Description: doc.Description,
		Markdown:    doc.Markdown,
		Source:      doc.Source,
		UpdatedAt:   doc.UpdatedAt,
	}
}

func templateErrorResp(err error) types.YapiResp {
	if err == nil {
		return okResp(nil)
	}
	code := int64(400)
	if strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "not configured") {
		code = 404
	}
	return types.YapiResp{Errcode: code, Errmsg: err.Error(), Data: nil}
}
