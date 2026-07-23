package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	docsvc "apimind/internal/service/doc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Docs 删除
func DeleteDocHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DocDeleteReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		actor := currentDocActor(r.Context(), svcCtx, r)
		code, msg, err := svcCtx.DocService.Delete(r.Context(), docsvc.DeleteInput{ID: req.Id, Actor: actor})
		writeYapiResp(r, w, &types.YapiResp{Errcode: code, Errmsg: msg}, err)
	}
}
