// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Revoke the current enterprise product session
func EnterpriseLogoutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if svcCtx == nil || !svcCtx.Config.Enterprise.Enabled || svcCtx.ECPLogin == nil {
			http.NotFound(w, r)
			return
		}
		cookie, err := r.Cookie(svcCtx.Config.Enterprise.ProductCookieName)
		if err != nil || cookie.Value == "" {
			clearEnterpriseCookie(w, svcCtx.Config.Enterprise.ProductCookieName, "/", svcCtx.Config.Enterprise.LocalMode, http.SameSiteStrictMode)
			httpx.OkJsonCtx(r.Context(), w, map[string]any{"errcode": 0, "errmsg": "成功！"})
			return
		}
		if err := svcCtx.ECPLogin.Logout(r.Context(), cookie.Value); err != nil {
			http.Error(w, "enterprise logout unavailable", http.StatusBadGateway)
			return
		}
		clearEnterpriseCookie(w, svcCtx.Config.Enterprise.ProductCookieName, "/", svcCtx.Config.Enterprise.LocalMode, http.SameSiteStrictMode)
		httpx.OkJsonCtx(r.Context(), w, map[string]any{"errcode": 0, "errmsg": "成功！"})
	}
}
