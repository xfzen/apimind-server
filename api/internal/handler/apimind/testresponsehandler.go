package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
)

// 测试非 envelope 响应
func TestResponseHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testResponse(w, r)
	}
}
