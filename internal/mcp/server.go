package mcp

import (
	"net/http"
	"strings"

	"apimind/internal/contract"
	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	AuthEnabled    bool
	Path           string
	AllowedOrigins []string
}

func RegisterRoutes(server *rest.Server, cfg Config, contracts *contract.Service, tokens TokenStore) {
	handler := Handler(cfg, contracts, tokens)
	path := normalizePath(cfg.Path)
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodDelete, http.MethodOptions} {
		server.AddRoute(rest.Route{Method: method, Path: path, Handler: handler.ServeHTTP})
	}
}

func Handler(cfg Config, contracts *contract.Service, tokens TokenStore) http.Handler {
	resolveRequestContext := devRequestContextFromToolRequest
	srv := newServer(contracts, resolveRequestContext)
	stream := mcpsdk.NewStreamableHTTPHandler(func(req *http.Request) *mcpsdk.Server {
		return srv
	}, &mcpsdk.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	handler := http.Handler(stream)
	if cfg.AuthEnabled {
		resolveRequestContext = requestContextFromToolRequest
		srv = newServer(contracts, resolveRequestContext)
		handler = mcpauth.RequireBearerToken(tokenVerifier(tokens), nil)(stream)
	}
	return originMiddleware(cfg.AllowedOrigins, handler)
}

func newServer(contracts *contract.Service, resolveRequestContext requestContextResolver) *mcpsdk.Server {
	srv := mcpsdk.NewServer(&mcpsdk.Implementation{
		Name:    "apimind-contract",
		Version: "0.1.0",
	}, nil)
	registerTools(srv, contracts, resolveRequestContext)
	return srv
}

func normalizePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return "/mcp"
	}
	if !strings.HasPrefix(path, "/") {
		return "/" + path
	}
	return path
}
