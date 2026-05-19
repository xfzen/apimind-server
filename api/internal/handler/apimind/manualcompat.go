package apimind

import (
	"net/http"

	"apimind/api/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func LoginByTokenCompatHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusFound)
	}
}

func LoginByLdapCompatHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httpx.OkJsonCtx(r.Context(), w, types.YapiResp{Errcode: 401, Errmsg: "LDAP 登录未开启", Data: nil})
	}
}
