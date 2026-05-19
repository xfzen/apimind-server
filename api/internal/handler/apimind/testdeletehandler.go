package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
)

// 测试 DELETE 回显
func TestDeleteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testBodyEcho(w, r)
	}
}
