package apimind

import (
	"net/http"

	"apimind/api/internal/logic/apimind"
	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"apimind/internal/auth"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 更新模板
func UpdateTemplateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.TemplateUpdateReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		user, authErr := auth.UserFromRequest(r.Context(), r, svcCtx.Sessions, svcCtx.Users)
		if authErr != nil {
			httpx.OkJsonCtx(r.Context(), w, &types.TemplateGetResp{YapiResp: types.YapiResp{Errcode: 40011, Errmsg: "请登录...", Data: nil}})
			return
		}

		l := apimind.NewUpdateTemplateLogic(r.Context(), svcCtx)
		resp, err := l.UpdateTemplateWithActor(&req, user.ID)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
