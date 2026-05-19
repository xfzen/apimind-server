package apimind

import (
	"net/http"

	"apimind/api/internal/logic/apimind"
	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// LDAP 用户登录
func LoginByLdapHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LdapLoginReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := apimind.NewLoginByLdapLogic(r.Context(), svcCtx)
		resp, err := l.LoginByLdap(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			if resp.Errcode != 0 {
				httpx.OkJsonCtx(r.Context(), w, types.YapiResp{
					Errcode: resp.Errcode,
					Errmsg:  resp.Errmsg,
					Data:    nil,
				})
				return
			}
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
