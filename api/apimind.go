package main

import (
	"flag"
	"fmt"
	"os"

	"apimind/api/internal/handler"
	"apimind/api/internal/svc"
	"apimind/config"
	contractmcp "apimind/internal/mcp"
	mockruntime "apimind/internal/mock"

	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/apimind.yaml", "the config file")

func main() {
	flag.Parse()

	c, err := config.Load(*configFile, os.LookupEnv)
	if err != nil {
		panic(err)
	}

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	mockruntime.RegisterRoutes(server, mockruntime.NewServer(*ctx.MockServer))
	if c.MCP.Enabled {
		contractmcp.RegisterRoutes(server, contractmcp.Config{
			AuthEnabled:    c.MCP.AuthEnabled,
			Path:           c.MCP.Path,
			AllowedOrigins: c.MCP.AllowedOrigins,
		}, ctx.ContractService, ctx.DocService, ctx.ContractTokens)
	}
	handler.RegisterCompatibilityRoutes(server, ctx)
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
