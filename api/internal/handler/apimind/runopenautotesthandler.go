package apimind

import (
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"

	"apimind/api/internal/svc"
)

// OpenAPI 运行自动化测试
func RunOpenAutoTestHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		data, code, msg, err := svcCtx.ColService.RunAutoTest(r.Context(), id, r.URL.Query().Get("token"), requestOrigin(r, svcCtx.Config.Port))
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
