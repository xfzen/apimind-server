package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	docsvc "apimind/internal/service/doc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Docs 单文档 HTML 导出
func ExportDocHTMLHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DocExportReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		actor := currentDocActor(r.Context(), svcCtx, r)
		item, code, msg, err := svcCtx.DocService.Get(r.Context(), docsvc.GetInput{ID: req.Id, Actor: actor})
		if err != nil || code != 0 {
			writeDocsError(r, w, code, msg, err)
			return
		}
		body := docsvc.ExportHTML(item.Title, []docsvc.DocItem{item})
		writeDocsHTMLDownload(w, "doc.html", body)
	}
}
