package apimind

import (
	"net/http"

	"apimind/api/internal/logic/apimind"
	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 修改项目头像/设置
func UpsetProjectHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UpsetProjectReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := apimind.NewUpsetProjectLogic(r.Context(), svcCtx)
		resp, err := l.UpsetProject(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
