package ecp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type httpResourceResolverFixture struct{ resource Resource }

func (r httpResourceResolverFixture) ResolveHTTPResource(context.Context, AuthorizationMapping, *http.Request) (Resource, error) {
	return r.resource, nil
}

type recordingAuthorizer struct {
	request Request
	allow   bool
}

func (a *recordingAuthorizer) Authorize(_ context.Context, request Request) (Decision, error) {
	a.request = request
	return Decision{Allow: a.allow, Reason: "policy_denied", PolicyVersion: 4}, nil
}
func (a *recordingAuthorizer) BatchAuthorize(context.Context, []Request) ([]Decision, error) {
	return nil, nil
}

func TestHTTPAuthorizationMiddlewareUsesInventoryPrincipalAndResource(t *testing.T) {
	principalResolver := NewPrincipalResolver(true, "enterprise_session", sessionClientFunc(func(context.Context, string) (connectorv1.SessionResolution, error) {
		return connectorv1.SessionResolution{PrincipalID: "principal-1", ExpiresAt: time.Now().Add(time.Hour)}, nil
	}))
	authorizer := &recordingAuthorizer{allow: true}
	middleware := NewHTTPAuthorizationMiddleware(HTTPAuthorizationConfig{
		Enabled: true, EnterpriseID: "enterprise-1", InstanceID: "instance-1", Inventory: AuthorizationInventory(),
		Principals: principalResolver, Authorizer: authorizer,
		Resources: httpResourceResolverFixture{resource: Resource{Type: "project", ID: "20", Version: 3}},
	})
	called := false
	handler := middleware(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		called = true
		if value, ok := HTTPAuthorizationFromContext(r.Context()); !ok || value.Principal.ID != "principal-1" || value.Decision.PolicyVersion != 4 {
			t.Fatalf("authorization context=%+v ok=%v", value, ok)
		}
	}))
	request := httptest.NewRequest(http.MethodGet, "/api/project/get?id=20", nil)
	request.AddCookie(&http.Cookie{Name: "enterprise_session", Value: "opaque"})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !called || authorizer.request.Action != "project.read" || authorizer.request.ResourceID != "20" || authorizer.request.PrincipalID != "principal-1" {
		t.Fatalf("status=%d called=%v request=%+v", response.Code, called, authorizer.request)
	}
}

func TestHTTPAuthorizationMiddlewareFailsClosedBeforeProtectedHandler(t *testing.T) {
	authorizer := &recordingAuthorizer{allow: false}
	principalResolver := NewPrincipalResolver(true, "enterprise_session", sessionClientFunc(func(context.Context, string) (connectorv1.SessionResolution, error) {
		return connectorv1.SessionResolution{PrincipalID: "principal-1", ExpiresAt: time.Now().Add(time.Hour)}, nil
	}))
	middleware := NewHTTPAuthorizationMiddleware(HTTPAuthorizationConfig{
		Enabled: true, Inventory: AuthorizationInventory(), Principals: principalResolver, Authorizer: authorizer,
		Resources: httpResourceResolverFixture{resource: Resource{Type: "project", ID: "20", Version: 3}},
	})
	called := false
	handler := middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	request := httptest.NewRequest(http.MethodGet, "/api/project/get?id=20", nil)
	request.AddCookie(&http.Cookie{Name: "enterprise_session", Value: "opaque"})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden || called {
		t.Fatalf("status=%d called=%v body=%s", response.Code, called, response.Body.String())
	}
}

func TestHTTPAuthorizationMiddlewareLeavesCommunityModeUntouched(t *testing.T) {
	called := false
	handler := NewHTTPAuthorizationMiddleware(HTTPAuthorizationConfig{Inventory: AuthorizationInventory()})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/not-in-inventory", nil))
	if !called {
		t.Fatal("community request was changed")
	}
}
