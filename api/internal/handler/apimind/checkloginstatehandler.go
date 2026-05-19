package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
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

		result, err := svcCtx.UserService.Status(r.Context(), r)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			resp := &types.UserStatusResp{
				YapiResp: types.YapiResp{
					Errcode: result.ErrCode,
					Errmsg:  result.ErrMsg,
					Data:    userInfo(result.User),
				},
				Ladp:        svcCtx.Config.Yapi.LDAPEnabled,
				CanRegister: svcCtx.Config.Yapi.RegisterEnabled,
			}
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
