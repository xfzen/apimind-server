package apimind

import (
	"net/http"

	"apimind/api/internal/svc"
)

// 测试多文件上传
func TestFilesUploadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		testUploadEcho(w, r)
	}
}
