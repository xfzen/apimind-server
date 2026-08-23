// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Complete the same-origin enterprise product login
func EnterpriseAuthCallbackHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.EnterpriseAuthCallbackReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		if svcCtx == nil || !svcCtx.Config.Enterprise.Enabled || svcCtx.ECPLogin == nil {
			http.NotFound(w, r)
			return
		}
		transaction, cookieErr := r.Cookie(enterpriseLoginCookie)
		if cookieErr != nil {
			http.Error(w, "enterprise login transaction missing", http.StatusUnauthorized)
			return
		}
		session, err := svcCtx.ECPLogin.Complete(r.Context(), transaction.Value, req.State, req.Code)
		if err != nil {
			clearEnterpriseCookie(w, enterpriseLoginCookie, "/api/enterprise/auth/callback", svcCtx.Config.Enterprise.LocalMode, http.SameSiteLaxMode)
			http.Error(w, "enterprise login failed", http.StatusUnauthorized)
			return
		}
		clearEnterpriseCookie(w, enterpriseLoginCookie, "/api/enterprise/auth/callback", svcCtx.Config.Enterprise.LocalMode, http.SameSiteLaxMode)
		setEnterpriseCookie(w, svcCtx.Config.Enterprise.ProductCookieName, session.SessionToken, "/", int(session.ExpiresAt.Sub(enterpriseNow()).Seconds()), svcCtx.Config.Enterprise.LocalMode, http.SameSiteStrictMode)
		http.Redirect(w, r, "/", http.StatusFound)
	}
}
