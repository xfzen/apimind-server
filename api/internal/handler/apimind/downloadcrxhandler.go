package apimind

import (
	"net/http"
	"os"
	"path/filepath"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 下载 cross-request 扩展
func DownloadCrxHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.Empty
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		for _, candidate := range []string{
			filepath.Clean("../yapi/static/attachment/cross-request.zip"),
			filepath.Clean("static/attachment/cross-request.zip"),
		} {
			if _, err := os.Stat(candidate); err == nil {
				w.Header().Set("Content-Disposition", "attachment; filename=crossRequest.zip")
				w.Header().Set("Content-Type", "application/zip")
				http.ServeFile(w, r, candidate)
				return
			}
		}
		http.NotFound(w, r)
	}
}
