package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
)

// 测试单文件上传
func TestSingleUploadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testUploadEcho(w, r)
	}
}
