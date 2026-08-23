package ecp

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type sessionClientFunc func(context.Context, string) (connectorv1.SessionResolution, error)

func (f sessionClientFunc) ResolveSession(ctx context.Context, token string) (connectorv1.SessionResolution, error) {
	return f(ctx, token)
}

func TestCommunityPrincipalResolverDoesNotCallECP(t *testing.T) {
	calls := 0
	resolver := NewPrincipalResolver(false, "", sessionClientFunc(func(context.Context, string) (connectorv1.SessionResolution, error) {
		calls++
		return connectorv1.SessionResolution{}, nil
	}))
	request := httptest.NewRequest("GET", "/", nil)
	if _, err := resolver.ResolveRequest(context.Background(), request); err != ErrEnterpriseDisabled {
		t.Fatalf("error = %v", err)
	}
	if calls != 0 {
		t.Fatalf("ECP calls = %d", calls)
	}
}

func TestEnterprisePrincipalResolverRejectsRevokedSession(t *testing.T) {
	resolver := NewPrincipalResolver(true, "enterprise_session", sessionClientFunc(func(_ context.Context, token string) (connectorv1.SessionResolution, error) {
		if token != "token" {
			t.Fatalf("token = %q", token)
		}
		return connectorv1.SessionResolution{PrincipalID: "principal-1", Revoked: true, ExpiresAt: time.Now().Add(time.Hour)}, nil
	}))
	request := httptest.NewRequest("GET", "/", nil)
	request.AddCookie(newCookie("enterprise_session", "token"))
	if _, err := resolver.ResolveRequest(context.Background(), request); err != ErrUnauthenticated {
		t.Fatalf("error = %v", err)
	}
}
