// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
)

// Begin the same-origin enterprise product login
func EnterpriseAuthStartHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if svcCtx == nil || !svcCtx.Config.Enterprise.Enabled || svcCtx.ECPLogin == nil {
			http.NotFound(w, r)
			return
		}
		transaction, err := svcCtx.ECPLogin.Begin(r.Context(), svcCtx.Config.Enterprise.AuthRedirectURI)
		if err != nil {
			http.Error(w, "enterprise login unavailable", http.StatusBadGateway)
			return
		}
		setEnterpriseCookie(w, enterpriseLoginCookie, transaction.Handle, "/api/enterprise/auth/callback", int(transaction.ExpiresAt.Sub(enterpriseNow()).Seconds()), svcCtx.Config.Enterprise.LocalMode, http.SameSiteLaxMode)
		http.Redirect(w, r, transaction.AuthorizationURL, http.StatusFound)
	}
}
