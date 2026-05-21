package mcp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"apimind/internal/contract"
	"apimind/internal/domain"
)

func TestTokenVerifierBuildsContractRequestContext(t *testing.T) {
	raw := "secret"
	store := fakeTokenStore{tok: &domain.ContractToken{
		Name:       "codex-token",
		TokenHash:  domain.HashContractToken(raw),
		ActorUID:   7,
		ActorName:  "codex",
		Source:     "codex",
		ProjectIDs: []int64{101},
		Enabled:    true,
	}}
	info, err := tokenVerifier(store)(context.Background(), raw, httptest.NewRequest("POST", "/mcp", nil))
	if err != nil {
		t.Fatal(err)
	}
	rc, ok := info.Extra[requestContextExtraKey].(contract.RequestContext)
	if !ok {
		t.Fatalf("missing request context: %#v", info.Extra)
	}
	if rc.Actor.Source != contract.SourceCodex {
		t.Fatalf("unexpected source: %s", rc.Actor.Source)
	}
	if len(rc.Scope.ProjectIDs) != 0 || len(rc.Scope.SpaceIDs) != 0 {
		t.Fatalf("MCP token should authenticate access, not restrict data scope: %+v", rc.Scope)
	}
}

func TestOriginMiddlewareDefaultsToLocalOrigins(t *testing.T) {
	nextCalled := false
	handler := originMiddleware(nil, httpHandlerFunc(func() {
		nextCalled = true
	}))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/mcp", nil))
	if !nextCalled {
		t.Fatalf("expected request without Origin to pass")
	}

	nextCalled = false
	req := httptest.NewRequest("POST", "/mcp", nil)
	req.Header.Set("Origin", "https://example.com")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != 403 || nextCalled {
		t.Fatalf("expected non-local origin denied, code=%d next=%v", rec.Code, nextCalled)
	}
}

type fakeTokenStore struct {
	tok *domain.ContractToken
}

func (s fakeTokenStore) FindEnabledByHash(ctx context.Context, tokenHash string) (*domain.ContractToken, error) {
	if s.tok != nil && s.tok.TokenHash == tokenHash {
		return s.tok, nil
	}
	return nil, nil
}

type httpHandlerFunc func()

func (f httpHandlerFunc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f()
}
