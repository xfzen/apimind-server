package apimind

import (
	"net/http"

	"apimind/api/internal/logic/apimind"
	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取开放接口列表
func ListOpenInterfacesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ListOpenReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := apimind.NewListOpenInterfacesLogic(r.Context(), svcCtx)
		resp, err := l.ListOpenInterfaces(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
