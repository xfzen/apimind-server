package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	docsvc "apimind/internal/service/doc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Docs 更新
func UpdateDocHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DocUpdateReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		actor := currentDocActor(r.Context(), svcCtx, r)
		data, code, msg, err := svcCtx.DocService.Update(r.Context(), docsvc.UpdateInput{
			ID:        req.Id,
			Title:     req.Title,
			Slug:      req.Slug,
			ContentMD: req.ContentMd,
			DocType:   req.DocType,
			Tags:      req.Tags,
			Actor:     actor,
		})
		writeYapiResp(r, w, &types.YapiResp{Errcode: code, Errmsg: msg, Data: data}, err)
	}
}
