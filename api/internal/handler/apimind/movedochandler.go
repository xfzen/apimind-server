package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	docsvc "apimind/internal/service/doc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Docs 移动排序
func MoveDocHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DocMoveReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		actor := currentDocActor(r.Context(), svcCtx, r)
		data, code, msg, err := svcCtx.DocService.Move(r.Context(), docsvc.MoveInput{
			ID:       req.Id,
			ParentID: req.ParentId,
			Sort:     req.Sort,
			Actor:    actor,
		})
		writeYapiResp(r, w, &types.YapiResp{Errcode: code, Errmsg: msg, Data: data}, err)
	}
}
