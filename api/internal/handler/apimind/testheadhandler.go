package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
)

// 测试 HEAD 回显
func TestHeadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testQueryEcho(w, r)
	}
}
