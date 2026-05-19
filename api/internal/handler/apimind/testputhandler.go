package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
)

// 测试 PUT 回显
func TestPutHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testBodyEcho(w, r)
	}
}
