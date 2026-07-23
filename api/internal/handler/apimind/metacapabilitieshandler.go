package apimind

import (
	"net/http"

	"apimind/api/internal/logic/apimind"
	"apimind/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 公开能力元数据
func MetaCapabilitiesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := apimind.NewMetaCapabilitiesLogic(r.Context(), svcCtx)
		resp, err := l.MetaCapabilities()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
