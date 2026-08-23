package apimind

import (
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"

	"apimind/api/internal/svc"
	ecpintegration "apimind/internal/ecp"
)

// OpenAPI 运行自动化测试
func RunOpenAutoTestHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		origin := requestOrigin(r, svcCtx.Config.Port)
		var data map[string]any
		var code int64
		var msg string
		var err error
		if authorization, ok := ecpintegration.HTTPAuthorizationFromContext(r.Context()); ok && authorization.Principal.Kind == "service" && authorization.Resource.Type == "project" {
			projectID, parseErr := strconv.ParseInt(authorization.Resource.ID, 10, 64)
			if parseErr != nil || projectID <= 0 {
				code, msg = 40022, "授权资源无效"
			} else {
				data, code, msg, err = svcCtx.ColService.RunAutoTestForProject(r.Context(), id, projectID, origin)
			}
		} else {
			data, code, msg, err = svcCtx.ColService.RunAutoTest(r.Context(), id, r.URL.Query().Get("token"), origin)
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err != nil {
			_ = json.NewEncoder(w).Encode(map[string]any{"errcode": 400, "errmsg": err.Error(), "data": nil})
			return
		}
		if code != 0 {
			_ = json.NewEncoder(w).Encode(map[string]any{"errcode": code, "errmsg": msg, "data": nil})
			return
		}
		_ = json.NewEncoder(w).Encode(data)
	}
}

func requestOrigin(r *http.Request, servicePort int) string {
	scheme := r.Header.Get("X-Forwarded-Proto")
	if scheme == "" {
		scheme = "http"
	}
	host, port, err := net.SplitHostPort(r.Host)
	if err == nil && servicePort > 0 && port != strconv.Itoa(servicePort) && isLoopbackHost(host) {
		return scheme + "://" + net.JoinHostPort(host, strconv.Itoa(servicePort))
	}
	return scheme + "://" + r.Host
}

func isLoopbackHost(host string) bool {
	host = strings.Trim(host, "[]")
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}
