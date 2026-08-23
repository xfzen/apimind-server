package mcp

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"apimind/internal/contract"
	"apimind/internal/domain"
	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const requestContextExtraKey = "apimind_contract_request_context"

type requestContextResolver func(context.Context, *mcpsdk.CallToolRequest) (contract.RequestContext, error)

type TokenStore interface {
	FindEnabledByHash(ctx context.Context, tokenHash string) (*domain.ContractToken, error)
}

func tokenVerifier(tokens TokenStore) mcpauth.TokenVerifier {
	return func(ctx context.Context, raw string, req *http.Request) (*mcpauth.TokenInfo, error) {
		if tokens == nil {
			return nil, errors.New("mcp token store is not configured")
		}
		tok, err := tokens.FindEnabledByHash(ctx, domain.HashContractToken(raw))
		if err != nil {
			return nil, err
		}
		if tok == nil {
			return nil, mcpauth.ErrInvalidToken
		}
		rc, err := contract.TokenRequestContext(*tok)
		if err != nil {
			if contract.IsPermissionDenied(err) {
				return nil, mcpauth.ErrInvalidToken
			}
			return nil, err
		}
		return &mcpauth.TokenInfo{
			UserID:     tok.Name,
			Scopes:     []string{"apimind.contract"},
			Expiration: time.Date(5000, 1, 1, 0, 0, 0, 0, time.UTC),
			Extra: map[string]any{
				requestContextExtraKey: rc,
			},
		}, nil
	}
}

func requestContextFromToolRequest(_ context.Context, req *mcpsdk.CallToolRequest) (contract.RequestContext, error) {
	if req == nil || req.Extra.TokenInfo == nil {
		return contract.RequestContext{}, contract.PermissionDenied("missing mcp token context")
	}
	rc, ok := req.Extra.TokenInfo.Extra[requestContextExtraKey].(contract.RequestContext)
	if !ok {
		return contract.RequestContext{}, contract.PermissionDenied("invalid mcp token context")
	}
	return rc, nil
}

func devRequestContextFromToolRequest(_ context.Context, _ *mcpsdk.CallToolRequest) (contract.RequestContext, error) {
	return contract.RequestContext{
		Actor: contract.Actor{UID: 0, Username: "codex-dev", Source: contract.SourceCodex},
		Scope: contract.Scope{},
	}, nil
}

func originMiddleware(allowed []string, next http.Handler) http.Handler {
	allowed = normalizeOrigins(allowed)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := strings.TrimSpace(r.Header.Get("Origin"))
		if origin != "" && !originAllowed(allowed, origin) {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, MCP-Protocol-Version, Mcp-Session-Id")
		w.Header().Set("Access-Control-Allow-Methods", strings.Join(TransportMethods(), ", "))
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func normalizeOrigins(origins []string) []string {
	out := make([]string, 0, len(origins))
	for _, origin := range origins {
		if trimmed := strings.TrimSpace(origin); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func originAllowed(allowed []string, origin string) bool {
	if len(allowed) == 0 {
		return isLocalOrigin(origin)
	}
	return slices.Contains(allowed, origin)
}

func isLocalOrigin(origin string) bool {
	return strings.HasPrefix(origin, "http://localhost:") ||
		strings.HasPrefix(origin, "http://127.0.0.1:") ||
		strings.HasPrefix(origin, "http://[::1]:")
}
