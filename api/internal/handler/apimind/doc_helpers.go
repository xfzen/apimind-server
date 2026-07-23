package apimind

import (
	"context"
	"net/http"

	"apimind/api/internal/svc"
	"apimind/api/internal/types"
	docsvc "apimind/internal/service/doc"
)

func currentDocActor(ctx context.Context, svcCtx *svc.ServiceContext, r *http.Request) docsvc.Actor {
	uid, username := currentUserMeta(r, svcCtx)
	userRole := ""
	if svcCtx.UserService != nil {
		if status, err := svcCtx.UserService.Status(ctx, r); err == nil && status.User != nil {
			userRole = status.User.Role
			username = status.User.Username
		}
	}
	return docsvc.Actor{UID: uid, Username: username, UserRole: userRole}
}

func writeDocsHTMLDownload(w http.ResponseWriter, filename string, body string) {
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	_, _ = w.Write([]byte(body))
}

func writeDocsError(r *http.Request, w http.ResponseWriter, code int64, msg string, err error) {
	writeYapiResp(r, w, &types.YapiResp{Errcode: code, Errmsg: msg, Data: nil}, err)
}
