package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 用户登出
func LogoutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.Empty
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		setYapiCookies(w, svcCtx.UserService.Logout())
		resp := &types.LogoutResp{
			YapiResp: types.YapiResp{
				Errcode: 0,
				Errmsg:  "成功！",
				Data:    nil,
			},
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
