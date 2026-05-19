package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	usersvc "apimind/internal/service/user"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 用户注册
func RegisterHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RegisterReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		result, cookies, err := svcCtx.UserService.Register(r.Context(), usersvc.RegisterInput{
			Email:    req.Email,
			Password: req.Password,
			Username: req.Username,
		})
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			if result.ErrCode == usersvc.ErrCodeOK {
				setYapiCookies(w, cookies)
			}
			resp := &types.RegisterResp{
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
