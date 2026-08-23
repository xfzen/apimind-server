package ecp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"apimind/internal/ecp/legacyauth"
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

type recordingServiceCredentialAuthorizer struct {
	credential string
	request    Request
	principal  string
	decision   Decision
	err        error
}

func (a *recordingServiceCredentialAuthorizer) AuthenticateServiceCredential(_ context.Context, credential string, request Request) (string, Decision, error) {
	a.credential = credential
	a.request = request
	return a.principal, a.decision, a.err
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

func TestHTTPAuthorizationMiddlewareMarksMappedLegacySessionDeprecated(t *testing.T) {
	now := time.Now().UTC()
	principalResolver := NewPrincipalResolver(true, "enterprise_session", sessionClientFunc(func(context.Context, string) (connectorv1.SessionResolution, error) {
		return connectorv1.SessionResolution{}, nil
	}))
	principalResolver.SetLegacyCompatibility(legacyauth.NewPolicy(legacyauth.Config{EnterpriseEnabled: true, CompatibilityEnabled: true, CompatibilityDeadline: now.Add(time.Hour)}, nil), legacyPrincipalFunc(func(context.Context, *http.Request) (legacyauth.ResolvedPrincipal, error) {
		return legacyauth.ResolvedPrincipal{PrincipalID: "principal-legacy", UserID: 42}, nil
	}))
	handler := NewHTTPAuthorizationMiddleware(HTTPAuthorizationConfig{
		Enabled: true, EnterpriseID: "enterprise-1", InstanceID: "instance-1", Inventory: AuthorizationInventory(),
		Principals: principalResolver, Authorizer: &recordingAuthorizer{allow: true}, Resources: httpResourceResolverFixture{resource: Resource{Type: "project", ID: "20", Version: 3}},
	})(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) { response.WriteHeader(http.StatusNoContent) }))
	request := httptest.NewRequest(http.MethodGet, "/api/project/get?id=20", nil)
	request.AddCookie(newCookie("_yapi_uid", "42"))
	request.AddCookie(newCookie("_yapi_token", "legacy-token"))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || response.Header().Get("Deprecation") != "true" || response.Header().Get("Sunset") == "" {
		t.Fatalf("status=%d headers=%v body=%s", response.Code, response.Header(), response.Body.String())
	}
}

func TestHTTPAuthorizationMiddlewareAuthenticatesServiceCredentialThroughECP(t *testing.T) {
	inventory := Inventory{Version: 1, Rules: []authorizationRule{{Kind: "http", Path: "/api/open/project", ActorSource: "service_credential", ReadAction: "project.read", WriteAction: "project.write", ResourceType: "project", ResourceResolver: "project_request"}}}
	credentials := &recordingServiceCredentialAuthorizer{principal: "cred-1", decision: Decision{Allow: true, Reason: "allowed", PolicyVersion: 4}}
	resolver := httpResourceResolverFixture{resource: Resource{Type: "project", ID: "7", Version: 2}}
	called := false
	handler := NewHTTPAuthorizationMiddleware(HTTPAuthorizationConfig{
		Enabled: true, EnterpriseID: "enterprise-1", InstanceID: "instance-1", Inventory: inventory,
		ServiceCredentials: credentials, Resources: resolver,
	})(http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
		called = true
		value, ok := HTTPAuthorizationFromContext(request.Context())
		if !ok || value.Principal.ID != "cred-1" || value.Principal.Kind != "service" || value.Decision.PolicyVersion != 4 {
			t.Fatalf("context=%+v ok=%v", value, ok)
		}
	}))
	request := httptest.NewRequest(http.MethodGet, "/api/open/project", nil)
	request.Header.Set("Authorization", "Bearer cred-1.secret")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !called {
		t.Fatalf("status=%d body=%s called=%v", response.Code, response.Body.String(), called)
	}
	if credentials.credential != "cred-1.secret" || credentials.request.EnterpriseID != "enterprise-1" || credentials.request.ApplicationInstanceID != "instance-1" || credentials.request.ResourceType != "project" || credentials.request.ResourceID != "7" || credentials.request.ResourceVersion != 2 || credentials.request.Action != "project.read" {
		t.Fatalf("credential=%q request=%+v", credentials.credential, credentials.request)
	}
}

func TestHTTPAuthorizationMiddlewareRejectsMissingServiceCredentialBeforeHandler(t *testing.T) {
	inventory := Inventory{Version: 1, Rules: []authorizationRule{{Kind: "http", Path: "/api/open/project", ActorSource: "service_credential", ReadAction: "project.read", ResourceType: "project", ResourceResolver: "project_request"}}}
	called := false
	handler := NewHTTPAuthorizationMiddleware(HTTPAuthorizationConfig{Enabled: true, Inventory: inventory, ServiceCredentials: &recordingServiceCredentialAuthorizer{}, Resources: httpResourceResolverFixture{resource: Resource{Type: "project", ID: "7"}}})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/open/project", nil))
	if response.Code != http.StatusUnauthorized || called {
		t.Fatalf("status=%d body=%s called=%v", response.Code, response.Body.String(), called)
	}
}

func TestHTTPAuthorizationMiddlewarePreservesAnonymousMockAndAuthorizesBearerMock(t *testing.T) {
	inventory := Inventory{Version: 1, Rules: []authorizationRule{{Kind: "http", PathPrefix: "/mock/", ActorSource: "anonymous_or_service_credential", ReadAction: "public.read", ResourceType: "project", ResourceResolver: "mock_path_project"}}}
	credentials := &recordingServiceCredentialAuthorizer{principal: "cred-1", decision: Decision{Allow: true, Reason: "allowed"}}
	var calls int
	handler := NewHTTPAuthorizationMiddleware(HTTPAuthorizationConfig{Enabled: true, Inventory: inventory, ServiceCredentials: credentials, Resources: httpResourceResolverFixture{resource: Resource{Type: "project", ID: "7"}}})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls++ }))
	anonymous := httptest.NewRequest(http.MethodGet, "/mock/7/ping", nil)
	handler.ServeHTTP(httptest.NewRecorder(), anonymous)
	if calls != 1 || credentials.credential != "" {
		t.Fatalf("anonymous calls=%d credential=%q", calls, credentials.credential)
	}
	bearer := httptest.NewRequest(http.MethodGet, "/mock/7/ping", nil)
	bearer.Header.Set("Authorization", "Bearer cred-1.secret")
	handler.ServeHTTP(httptest.NewRecorder(), bearer)
	if calls != 2 || credentials.credential != "cred-1.secret" {
		t.Fatalf("bearer calls=%d credential=%q", calls, credentials.credential)
	}
}
