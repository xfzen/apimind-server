package mcp

import (
	"net/http"
	"strings"

	"apimind/internal/contract"
	ecpintegration "apimind/internal/ecp"
	docsvc "apimind/internal/service/doc"
	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	AuthEnabled            bool
	EnterpriseEnabled      bool
	EnterpriseID           string
	InstanceID             string
	ServiceCredentials     ecpintegration.ServiceCredentialAuthorizer
	AuthorizationInventory ecpintegration.Inventory
	Path                   string
	AllowedOrigins         []string
}

const (
	ContractVersion = "apimind-mcp-v1"
	DefaultPath     = "/mcp"
)

var transportMethods = []string{http.MethodGet, http.MethodPost, http.MethodDelete, http.MethodOptions}

func TransportMethods() []string {
	return append([]string(nil), transportMethods...)
}

func RegisterRoutes(server *rest.Server, cfg Config, contracts *contract.Service, docs *docsvc.Service, tokens TokenStore) {
	handler := Handler(cfg, contracts, docs, tokens)
	path := normalizePath(cfg.Path)
	for _, method := range TransportMethods() {
		server.AddRoute(rest.Route{Method: method, Path: path, Handler: handler.ServeHTTP})
	}
}

func Handler(cfg Config, contracts *contract.Service, docs *docsvc.Service, tokens TokenStore) http.Handler {
	resolveRequestContext := devRequestContextFromToolRequest
	srv := newServer(contracts, docs, resolveRequestContext)
	stream := mcpsdk.NewStreamableHTTPHandler(func(req *http.Request) *mcpsdk.Server {
		return srv
	}, &mcpsdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	handler := http.Handler(stream)
	if cfg.AuthEnabled {
		resolveRequestContext = requestContextFromToolRequest
		srv = newServer(contracts, docs, resolveRequestContext)
		handler = mcpauth.RequireBearerToken(tokenVerifier(tokens), nil)(stream)
	}
	if cfg.EnterpriseEnabled {
		resolveRequestContext = enterpriseRequestContextResolver{enterpriseID: cfg.EnterpriseID, instanceID: cfg.InstanceID, inventory: cfg.AuthorizationInventory, credentials: cfg.ServiceCredentials, contracts: contracts}.Resolve
		srv = newServer(contracts, docs, resolveRequestContext)
		stream = mcpsdk.NewStreamableHTTPHandler(func(*http.Request) *mcpsdk.Server { return srv }, &mcpsdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
		handler = mcpauth.RequireBearerToken(enterpriseTokenVerifier(), nil)(stream)
	}
	return originMiddleware(cfg.AllowedOrigins, handler)
}

func newServer(contracts *contract.Service, docs *docsvc.Service, resolveRequestContext requestContextResolver) *mcpsdk.Server {
	srv := mcpsdk.NewServer(&mcpsdk.Implementation{
		Name:    "apimind-contract",
		Version: "0.1.0",
	}, nil)
	registerTools(srv, contracts, docs, resolveRequestContext)
	return srv
}

func normalizePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return DefaultPath
	}
	if !strings.HasPrefix(path, "/") {
		return "/" + path
	}
	return path
}
