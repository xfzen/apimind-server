package apimind

import (
	"net/http"

	"apimind/api/internal/logic/apimind"
	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// ExportFullPluginDataHandler serves the YApi gen-services plugin export endpoint.
func ExportFullPluginDataHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.OpenPluginExportFullReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := apimind.NewExportFullPluginDataLogic(r.Context(), svcCtx)
		data, code, msg, err := l.ExportFullPluginData(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if code != 0 {
			httpx.OkJsonCtx(r.Context(), w, types.YapiResp{Errcode: code, Errmsg: msg, Data: nil})
			return
		}

		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", "attachment; filename=api.json")
		httpx.OkJsonCtx(r.Context(), w, data)
	}
}
