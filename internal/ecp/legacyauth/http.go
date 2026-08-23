package legacyauth

import (
	"encoding/json"
	"net/http"
)

var legacyAuthenticationPaths = map[string]struct{}{
	"/api/user/login":          {},
	"/api/user/login_by_ldap":  {},
	"/api/user/login_by_token": {},
	"/api/user/reg":            {},
}

func NewHTTPMiddleware(policy *Policy) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
			if request.Method != http.MethodPost {
				next.ServeHTTP(response, request)
				return
			}
			if _, protected := legacyAuthenticationPaths[request.URL.Path]; !protected {
				next.ServeHTTP(response, request)
				return
			}
			decision := policy.AllowLegacyAuthentication()
			if !decision.Allow {
				response.Header().Set("Content-Type", "application/json")
				response.Header().Set("X-ApiMind-Reason", decision.Reason)
				response.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(response).Encode(map[string]any{"errcode": 403, "errmsg": ReasonLegacyAuthDisabled, "data": nil})
				return
			}
			if decision.Reason == ReasonCompatibilityWindow {
				response.Header().Set("Deprecation", "true")
				response.Header().Set("Sunset", decision.Deadline.UTC().Format(http.TimeFormat))
				response.Header().Set("X-ApiMind-Legacy-Auth", "compat")
			}
			next.ServeHTTP(response, request)
		})
	}
}
