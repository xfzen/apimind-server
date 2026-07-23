package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	docsvc "apimind/internal/service/doc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Workspace Docs HTML 导出
func ExportWorkspaceDocsHTMLHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DocExportReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		actor := currentDocActor(r.Context(), svcCtx, r)
		project, code, msg, err := svcCtx.DocService.EnsureWorkspaceProject(r.Context(), req.WorkspaceId, actor)
		if err != nil || code != 0 {
			writeDocsError(r, w, code, msg, err)
			return
		}
		items, code, msg, err := svcCtx.DocService.List(r.Context(), docsvc.ListInput{
			Scope: docsvc.Scope{WorkspaceID: req.WorkspaceId, ProjectID: project.ID},
			Actor: actor,
		})
		if err != nil || code != 0 {
			writeDocsError(r, w, code, msg, err)
			return
		}
		body := docsvc.ExportHTML("Workspace Docs", items)
		writeDocsHTMLDownload(w, "workspace-docs.html", body)
	}
}
