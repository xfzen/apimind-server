package apimind

import (
	"net/http"

	"apimind/api/internal/logic/apimind"
	"apimind/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 公开 YApi HTTP 兼容元数据
func MetaCompatibilityHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := apimind.NewMetaCompatibilityLogic(r.Context(), svcCtx)
		resp, err := l.MetaCompatibility()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
