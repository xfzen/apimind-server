package apimind

import (
	"net/http"

	"apimind/api/internal/logic/apimind"
	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 修改分组成员角色
func ChangeGroupMemberRoleHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.GroupMemberChangeReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := apimind.NewChangeGroupMemberRoleLogic(r.Context(), svcCtx)
		resp, err := l.ChangeGroupMemberRole(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
