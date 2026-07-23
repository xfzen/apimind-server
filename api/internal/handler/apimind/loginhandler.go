package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	usersvc "apimind/internal/service/user"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 用户登录
func LoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LoginReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		result, cookies, err := svcCtx.UserService.Login(r.Context(), usersvc.LoginInput{
			Email:    req.Email,
			Password: req.Password,
		})
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			if result.ErrCode == usersvc.ErrCodeOK {
				setYapiCookies(w, cookies)
			}
			resp := &types.LoginResp{
				YapiResp: types.YapiResp{
					Errcode: result.ErrCode,
					Errmsg:  result.ErrMsg,
				},
			}
			if result.User != nil {
				resp.Data = userInfo(result.User).(types.UserInfo)
			}
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
