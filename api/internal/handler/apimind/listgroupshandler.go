package apimind

import (
	"net/http"

	"apimind/api/internal/logic/apimind"
	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取分组列表
func ListGroupsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, ok := uidFromRequest(r)
		if !ok {
			httpx.OkJsonCtx(r.Context(), w, types.GroupListResp{
				YapiResp: types.YapiResp{Errcode: 40011, Errmsg: "请登录...", Data: nil},
			})
			return
		}

		var req types.Empty
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := apimind.NewListGroupsLogic(r.Context(), svcCtx)
		resp, err := l.ListGroups(&req, uid)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
