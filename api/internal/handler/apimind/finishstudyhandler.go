package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
	"go.mongodb.org/mongo-driver/bson"
)

// 完成学习引导
func FinishStudyHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.Empty
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		uid, ok := uidFromRequest(r)
		if !ok {
			httpx.OkJsonCtx(r.Context(), w, &types.FinishStudyResp{
				YapiResp: types.YapiResp{Errcode: 40011, Errmsg: "请登录...", Data: nil},
			})
			return
		}

		err := svcCtx.Users.Update(r.Context(), uid, bson.M{"study": true})
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			resp := &types.FinishStudyResp{YapiResp: types.YapiResp{Errcode: 0, Errmsg: "成功！", Data: nil}}
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
