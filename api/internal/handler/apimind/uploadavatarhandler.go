package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 上传头像
func UploadAvatarHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UploadAvatarReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		uid, ok := uidFromRequest(r)
		if !ok {
			httpx.OkJsonCtx(r.Context(), w, &types.UserOpResp{
				YapiResp: types.YapiResp{Errcode: 40011, Errmsg: "请登录...", Data: nil},
			})
			return
		}
		basecode, contentType, ok := parseAvatarBasecode(req.Basecode)
		if !ok {
			httpx.OkJsonCtx(r.Context(), w, &types.UserOpResp{
				YapiResp: types.YapiResp{Errcode: 400, Errmsg: "仅支持jpeg和png格式的图片", Data: nil},
			})
			return
		}
		if err := svcCtx.Avatars.Upsert(r.Context(), uid, basecode, contentType); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			resp := &types.UserOpResp{YapiResp: types.YapiResp{Errcode: 0, Errmsg: "成功！", Data: nil}}
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
