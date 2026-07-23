package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
)

// 测试 raw body
func TestRawHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testRawEcho(w, r)
	}
}
