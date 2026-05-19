package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取用户头像
func GetAvatarHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AvatarReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		uid := req.Uid
		if uid <= 0 {
			if currentUID, ok := uidFromRequest(r); ok {
				uid = currentUID
			}
		}
		if uid <= 0 {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(defaultAvatarPNG())
			return
		}
		avatar, err := svcCtx.Avatars.Get(r.Context(), uid)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if avatar == nil || avatar.Basecode == "" {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(defaultAvatarPNG())
			return
		}
		payload, err := decodeAvatarBasecode(avatar.Basecode)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		contentType := avatar.Type
		if contentType == "" {
			contentType = "image/png"
		}
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write(payload)
	}
}
