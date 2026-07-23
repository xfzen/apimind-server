package apimind

import (
	"fmt"
	"net/http"

	"apimind/api/internal/logic/apimind"
	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// ExportSwaggerPluginDataHandler serves the YApi Swagger export plugin route.
func ExportSwaggerPluginDataHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PluginExportReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		data, code, msg, err := apimind.ExportSwaggerPluginData(r.Context(), svcCtx, &req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if code != 0 {
			httpx.OkJsonCtx(r.Context(), w, types.YapiResp{Errcode: code, Errmsg: msg, Data: nil})
			return
		}

		w.Header().Set("Content-Type", data.ContentType)
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", data.Filename))
		_, _ = w.Write(data.Body)
	}
}
