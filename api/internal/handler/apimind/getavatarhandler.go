package apimind

import (
	"net/http"
	"strconv"

	"apimind/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取用户头像
func GetAvatarHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var uid int64
		if rawUID := r.URL.Query().Get("uid"); rawUID != "" {
			parsedUID, err := strconv.ParseInt(rawUID, 10, 64)
			if err == nil {
				uid = parsedUID
			}
		}
		if uid <= 0 {
			if currentUID, ok := uidFromRequest(r); ok {
				uid = currentUID
			}
		}
		if uid <= 0 {
			data, contentType := defaultAvatarImage()
			w.Header().Set("Content-Type", contentType)
			_, _ = w.Write(data)
			return
		}
		avatar, err := svcCtx.Avatars.Get(r.Context(), uid)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if avatar == nil || avatar.Basecode == "" {
			data, contentType := defaultAvatarImage()
			w.Header().Set("Content-Type", contentType)
			_, _ = w.Write(data)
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
