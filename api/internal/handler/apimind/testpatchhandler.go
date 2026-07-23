package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
)

// 测试 PATCH 回显
func TestPatchHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testBodyEcho(w, r)
	}
}
