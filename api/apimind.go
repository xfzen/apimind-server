package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"apimind/api/internal/handler"
	"apimind/api/internal/svc"
	"apimind/config"
	ecpintegration "apimind/internal/ecp"
	legacyauth "apimind/internal/ecp/legacyauth"
	"apimind/internal/httpserver"
	contractmcp "apimind/internal/mcp"
	mockruntime "apimind/internal/mock"

	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/apimind.yaml", "the config file")
var healthcheckURL = flag.String("healthcheck", "", "probe an HTTP health endpoint and exit")

func main() {
	flag.Parse()
	if *healthcheckURL != "" {
		client := &http.Client{Timeout: 2 * time.Second}
		if err := runHealthcheck(client, *healthcheckURL); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	c, err := config.Load(*configFile, os.LookupEnv)
	if err != nil {
		panic(err)
	}

	httpserver.ConfigureRequestLogging(&c.RestConf)
	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()
	server.Use(rest.ToMiddleware(httpserver.RequestLog))

	ctx := svc.NewServiceContext(c)
	if ctx.ECPAuditDispatcher != nil {
		dispatchContext, cancelDispatch := context.WithCancel(context.Background())
		defer cancelDispatch()
		go ctx.ECPAuditDispatcher.Run(dispatchContext, 5*time.Second)
	}
	server.Use(rest.ToMiddleware(legacyauth.NewHTTPMiddleware(ctx.LegacyAuthPolicy)))
	server.Use(rest.ToMiddleware(ecpintegration.NewHTTPAuthorizationMiddleware(ecpintegration.HTTPAuthorizationConfig{
		Enabled: c.Enterprise.Enabled, EnterpriseID: c.Enterprise.EnterpriseID, InstanceID: c.Enterprise.InstanceID,
		Inventory: ecpintegration.AuthorizationInventory(), Principals: ctx.ECPPrincipals,
		Authorizer: ctx.ECPAuthorizer, ServiceCredentials: ctx.ECPClient, Resources: ctx,
		LegacyObserver: ecpintegration.NewLegacyUsageObserver(ctx.ECPAuditOutbox),
		Specialized: func(mapping ecpintegration.AuthorizationMapping, _ *http.Request) bool {
			return mapping.ActorSource == "signed_delegation"
		},
	})))
	mockruntime.RegisterRoutes(server, mockruntime.NewServer(*ctx.MockServer))
	if c.MCP.Enabled {
		contractmcp.RegisterRoutes(server, contractmcp.Config{
			AuthEnabled:            c.MCP.AuthEnabled,
			EnterpriseEnabled:      c.Enterprise.Enabled,
			EnterpriseID:           c.Enterprise.EnterpriseID,
			InstanceID:             c.Enterprise.InstanceID,
			ServiceCredentials:     ctx.ECPClient,
			AuthorizationInventory: ecpintegration.AuthorizationInventory(),
			Path:                   c.MCP.Path,
			AllowedOrigins:         c.MCP.AllowedOrigins,
		}, ctx.ContractService, ctx.DocService, ctx.ContractTokens)
	}
	handler.RegisterCompatibilityRoutes(server, ctx)
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}

func runHealthcheck(client *http.Client, url string) error {
	response, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("healthcheck request failed: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("healthcheck returned HTTP %d", response.StatusCode)
	}
	return nil
}
