package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
)

// 测试 OPTIONS 回显
func TestOptionsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testQueryEcho(w, r)
	}
}
