package ecp

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"apimind/internal/ecp/legacyauth"
	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type sessionClientFunc func(context.Context, string) (connectorv1.SessionResolution, error)

func (f sessionClientFunc) ResolveSession(ctx context.Context, token string) (connectorv1.SessionResolution, error) {
	return f(ctx, token)
}

type productUserResolverFunc func(context.Context, ProductIdentity) (int64, error)

func (f productUserResolverFunc) ResolveProductUser(ctx context.Context, identity ProductIdentity) (int64, error) {
	return f(ctx, identity)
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

func TestEnterprisePrincipalResolverProjectsProductIdentity(t *testing.T) {
	resolver := NewPrincipalResolver(true, "enterprise_session", sessionClientFunc(func(context.Context, string) (connectorv1.SessionResolution, error) {
		return connectorv1.SessionResolution{PrincipalID: "principal-1", DisplayName: "Member", Email: "member@example.com", LegacySubject: "42", ExpiresAt: time.Now().Add(time.Hour)}, nil
	}))
	resolver.SetProductIdentityBridge(productUserResolverFunc(func(_ context.Context, identity ProductIdentity) (int64, error) {
		if identity.PrincipalID != "principal-1" || identity.LegacySubject != "42" {
			t.Fatalf("identity=%+v", identity)
		}
		return 42, nil
	}))
	request := httptest.NewRequest("GET", "/", nil)
	request.AddCookie(newCookie("enterprise_session", "token"))
	principal, err := resolver.ResolveRequest(context.Background(), request)
	if err != nil || principal.ProductUserID != 42 {
		t.Fatalf("principal=%+v err=%v", principal, err)
	}
}

type legacyPrincipalFunc func(context.Context, *http.Request) (legacyauth.ResolvedPrincipal, error)

func (f legacyPrincipalFunc) ResolveLegacyPrincipal(ctx context.Context, request *http.Request) (legacyauth.ResolvedPrincipal, error) {
	return f(ctx, request)
}

type dualSessionClient struct {
	principalID string
	revoked     string
}

func (c *dualSessionClient) ResolveSession(context.Context, string) (connectorv1.SessionResolution, error) {
	return connectorv1.SessionResolution{PrincipalID: c.principalID, ExpiresAt: time.Now().Add(time.Hour)}, nil
}
func (c *dualSessionClient) RevokeProductSession(_ context.Context, token string) error {
	c.revoked = token
	return nil
}

func TestCompatibilityResolvesMappedLegacySession(t *testing.T) {
	now := time.Now().UTC()
	resolver := NewPrincipalResolver(true, "enterprise_session", &dualSessionClient{principalID: "principal-product"})
	resolver.SetLegacyCompatibility(legacyauth.NewPolicy(legacyauth.Config{EnterpriseEnabled: true, CompatibilityEnabled: true, CompatibilityDeadline: now.Add(time.Hour)}, nil), legacyPrincipalFunc(func(context.Context, *http.Request) (legacyauth.ResolvedPrincipal, error) {
		return legacyauth.ResolvedPrincipal{PrincipalID: "principal-legacy", UserID: 42}, nil
	}))
	request := httptest.NewRequest("GET", "/", nil)
	request.AddCookie(newCookie("_yapi_uid", "42"))
	request.AddCookie(newCookie("_yapi_token", "legacy-token"))
	principal, err := resolver.ResolveRequest(context.Background(), request)
	if err != nil || principal.ID != "principal-legacy" || !principal.Legacy {
		t.Fatalf("principal=%+v err=%v", principal, err)
	}
}

func TestDualSessionConflictRevokesProductSession(t *testing.T) {
	now := time.Now().UTC()
	client := &dualSessionClient{principalID: "principal-product"}
	resolver := NewPrincipalResolver(true, "enterprise_session", client)
	resolver.SetLegacyCompatibility(legacyauth.NewPolicy(legacyauth.Config{EnterpriseEnabled: true, CompatibilityEnabled: true, CompatibilityDeadline: now.Add(time.Hour)}, nil), legacyPrincipalFunc(func(context.Context, *http.Request) (legacyauth.ResolvedPrincipal, error) {
		return legacyauth.ResolvedPrincipal{PrincipalID: "principal-legacy", UserID: 42}, nil
	}))
	request := httptest.NewRequest("GET", "/", nil)
	request.AddCookie(newCookie("enterprise_session", "product-token"))
	request.AddCookie(newCookie("_yapi_uid", "42"))
	request.AddCookie(newCookie("_yapi_token", "legacy-token"))
	_, err := resolver.ResolveRequest(context.Background(), request)
	if !errors.Is(err, ErrDualSessionConflict) || client.revoked != "product-token" {
		t.Fatalf("err=%v revoked=%q", err, client.revoked)
	}
}
