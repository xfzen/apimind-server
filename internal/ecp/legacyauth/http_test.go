package legacyauth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestLegacyEndpointMiddlewareEnforcesModeAndDeadline(t *testing.T) {
	now := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	called := false
	next := http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		called = true
		response.WriteHeader(http.StatusNoContent)
	})

	denied := NewHTTPMiddleware(NewPolicy(Config{EnterpriseEnabled: true}, fixedClock{now}))(next)
	response := httptest.NewRecorder()
	denied.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/user/login", nil))
	if response.Code != http.StatusForbidden || called || response.Header().Get("X-ApiMind-Reason") != ReasonLegacyAuthDisabled {
		t.Fatalf("status=%d called=%v headers=%v", response.Code, called, response.Header())
	}

	called = false
	compat := NewHTTPMiddleware(NewPolicy(Config{EnterpriseEnabled: true, CompatibilityEnabled: true, CompatibilityDeadline: now.Add(time.Hour)}, fixedClock{now}))(next)
	response = httptest.NewRecorder()
	compat.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/user/login", nil))
	if response.Code != http.StatusNoContent || !called || response.Header().Get("Deprecation") != "true" || response.Header().Get("Sunset") == "" {
		t.Fatalf("status=%d called=%v headers=%v", response.Code, called, response.Header())
	}
}

func TestLegacyEndpointMiddlewareDoesNotChangeCommunityMode(t *testing.T) {
	called := false
	handler := NewHTTPMiddleware(NewPolicy(Config{}, nil))(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		called = true
		response.WriteHeader(http.StatusNoContent)
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/user/reg", nil))
	if response.Code != http.StatusNoContent || !called || response.Header().Get("Deprecation") != "" {
		t.Fatalf("status=%d called=%v headers=%v", response.Code, called, response.Header())
	}
}
