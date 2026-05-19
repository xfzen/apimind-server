package apimind

import (
	"encoding/json"
	"io"
	"net/http"

	"apimind/api/internal/logic/apimind"
	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// Schema 转示例 JSON
func Schema2JsonHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.Schema2JsonReq
		body, readErr := io.ReadAll(r.Body)
		if readErr != nil {
			httpx.ErrorCtx(r.Context(), w, readErr)
			return
		}
		if len(body) > 0 {
			var payload map[string]any
			if err := json.Unmarshal(body, &payload); err != nil {
				httpx.ErrorCtx(r.Context(), w, err)
				return
			}
			switch schema := payload["schema"].(type) {
			case string:
				req.Schema = schema
			case nil:
				req.Schema = ""
			default:
				encoded, err := json.Marshal(schema)
				if err != nil {
					httpx.ErrorCtx(r.Context(), w, err)
					return
				}
				req.Schema = string(encoded)
			}
		} else {
			if err := httpx.Parse(r, &req); err != nil {
				httpx.ErrorCtx(r.Context(), w, err)
				return
			}
		}

		l := apimind.NewSchema2JsonLogic(r.Context(), svcCtx)
		resp, err := l.Schema2Json(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else if resp.Errcode == 0 {
			httpx.OkJsonCtx(r.Context(), w, resp.Data)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
