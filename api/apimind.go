package main

import (
	"flag"
	"fmt"
	"net/http"

	"apimind/api/internal/handler"
	apimindhandler "apimind/api/internal/handler/apimind"
	"apimind/api/internal/svc"
	"apimind/config"
	contractmcp "apimind/internal/mcp"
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
	if c.MCP.Enabled {
		contractmcp.RegisterRoutes(server, contractmcp.Config{
			AuthEnabled:    c.MCP.AuthEnabled,
			Path:           c.MCP.Path,
			AllowedOrigins: c.MCP.AllowedOrigins,
		}, ctx.ContractService, ctx.TemplateService, ctx.ContractTokens)
	}
	addManualCompatRoutes(server)
	server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    "/api/interface/solve_conflict",
		Handler: apimindhandler.SolveConflictHandler(ctx),
	})
	server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    "/api/ws_plugin/wiki_desc/solve_conflict",
		Handler: apimindhandler.WikiConflictHandler(ctx),
	})
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}

func addManualCompatRoutes(server *rest.Server) {
	for _, method := range []string{
		http.MethodGet,
		http.MethodPost,
		http.MethodPut,
		http.MethodDelete,
		http.MethodPatch,
		http.MethodOptions,
		http.MethodHead,
	} {
		server.AddRoute(rest.Route{
			Method:  method,
			Path:    "/api/user/login_by_token",
			Handler: apimindhandler.LoginByTokenCompatHandler(),
		})
	}
	for _, method := range []string{
		http.MethodGet,
		http.MethodPut,
		http.MethodDelete,
		http.MethodPatch,
		http.MethodOptions,
		http.MethodHead,
	} {
		server.AddRoute(rest.Route{
			Method:  method,
			Path:    "/api/user/login_by_ldap",
			Handler: apimindhandler.LoginByLdapCompatHandler(),
		})
	}
}
