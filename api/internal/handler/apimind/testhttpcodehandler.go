package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
)

// 测试 HTTP 状态码
func TestHttpCodeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testHttpCodeEcho(w, r)
	}
}
