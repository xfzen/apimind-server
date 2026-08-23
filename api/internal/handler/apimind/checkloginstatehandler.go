package apimind

import (
	"errors"
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/auth"
	ecpintegration "apimind/internal/ecp"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取登录状态
func CheckLoginStateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.Empty
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		if svcCtx.Config.Enterprise.Enabled && svcCtx.ECPPrincipals != nil {
			principal, resolveErr := svcCtx.ECPPrincipals.ResolveRequest(r.Context(), r)
			if resolveErr == nil && principal.ProductUserID > 0 {
				r = r.WithContext(auth.WithAuthenticatedUserID(r.Context(), principal.ProductUserID))
			} else if errors.Is(resolveErr, ecpintegration.ErrDualSessionConflict) {
				svcCtx.ECPPrincipals.ClearAuthCookies(w)
			}
		}
		result, err := svcCtx.UserService.Status(r.Context(), r)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			legacyAllowed := svcCtx.LegacyAuthPolicy == nil || svcCtx.LegacyAuthPolicy.AllowLegacyAuthentication().Allow
			resp := &types.UserStatusResp{
				YapiResp: types.YapiResp{
					Errcode: result.ErrCode,
					Errmsg:  result.ErrMsg,
					Data:    userInfo(result.User),
				},
				Ladp:        legacyAllowed && svcCtx.Config.Yapi.LDAPEnabled,
				CanRegister: legacyAllowed && svcCtx.Config.Yapi.RegisterEnabled,
			}
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
