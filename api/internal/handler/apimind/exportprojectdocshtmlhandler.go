package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	docsvc "apimind/internal/service/doc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Project Wiki HTML 导出
func ExportProjectDocsHTMLHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DocExportReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		actor := currentDocActor(r.Context(), svcCtx, r)
		items, code, msg, err := svcCtx.DocService.List(r.Context(), docsvc.ListInput{
			Scope: docsvc.Scope{WorkspaceID: req.WorkspaceId, ProjectID: req.ProjectId},
			Actor: actor,
		})
		if err != nil || code != 0 {
			writeDocsError(r, w, code, msg, err)
			return
		}
		body := docsvc.ExportHTML("Project Wiki", items)
		writeDocsHTMLDownload(w, "project-docs.html", body)
	}
}
