package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"strconv"

	"apimind/api/internal/handler"
	"apimind/api/internal/svc"
	"apimind/config"
	mockruntime "apimind/internal/mock"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/apimind.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	mockruntime.RegisterRoutes(server, mockruntime.NewServer(*ctx.MockServer))
	server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    "/api/open/run_auto_test",
		Handler: openRunAutoTestHandler(ctx),
	})
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}

func openRunAutoTestHandler(ctx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		data, code, msg, err := ctx.ColService.RunAutoTest(r.Context(), id, r.URL.Query().Get("token"), requestOrigin(r))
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

func requestOrigin(r *http.Request) string {
	scheme := r.Header.Get("X-Forwarded-Proto")
	if scheme == "" {
		scheme = "http"
	}
	return scheme + "://" + r.Host
}
