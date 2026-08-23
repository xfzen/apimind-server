package ecp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"apimind/internal/auth"
)

type HTTPResourceResolver interface {
	ResolveHTTPResource(context.Context, AuthorizationMapping, *http.Request) (Resource, error)
}

type ServiceCredentialAuthorizer interface {
	AuthenticateServiceCredential(context.Context, string, Request) (string, Decision, error)
}

type LegacySessionObserver interface {
	ObserveLegacySession(context.Context, Principal, AuthorizationSurface) error
}

type HTTPAuthorizationConfig struct {
	Enabled            bool
	EnterpriseID       string
	InstanceID         string
	Inventory          Inventory
	Principals         *PrincipalResolver
	Authorizer         Authorizer
	ServiceCredentials ServiceCredentialAuthorizer
	Resources          HTTPResourceResolver
	Specialized        func(AuthorizationMapping, *http.Request) bool
	LegacyObserver     LegacySessionObserver
}

type authorizationContextKey struct{}

type AuthorizationContext struct {
	Surface   AuthorizationSurface
	Mapping   AuthorizationMapping
	Principal Principal
	Resource  Resource
	Decision  Decision
}

func HTTPAuthorizationFromContext(ctx context.Context) (AuthorizationContext, bool) {
	value, ok := ctx.Value(authorizationContextKey{}).(AuthorizationContext)
	return value, ok
}

func NewHTTPAuthorizationMiddleware(config HTTPAuthorizationConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !config.Enabled {
				next.ServeHTTP(w, r)
				return
			}
			surface := AuthorizationSurface{ID: "http:" + r.Method + ":" + r.URL.Path, Kind: "http", Method: r.Method, Path: r.URL.Path}
			mapping, ok := config.Inventory.Resolve(surface)
			if !ok {
				writeAuthorizationDenial(w, http.StatusServiceUnavailable, "authorization_surface_unclassified")
				return
			}
			if mapping.PublicReason != "" || (config.Specialized != nil && config.Specialized(mapping, r)) {
				next.ServeHTTP(w, r)
				return
			}
			if mapping.ActorSource == "anonymous_or_service_credential" && !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
				next.ServeHTTP(w, r)
				return
			}
			if mapping.ActorSource == "service_credential" || mapping.ActorSource == "anonymous_or_service_credential" {
				authorization := r.Header.Get("Authorization")
				if config.ServiceCredentials == nil || config.Resources == nil || !strings.HasPrefix(authorization, "Bearer ") || strings.TrimSpace(strings.TrimPrefix(authorization, "Bearer ")) == "" {
					writeAuthorizationDenial(w, http.StatusUnauthorized, "service_credential_required")
					return
				}
				resource, err := config.Resources.ResolveHTTPResource(r.Context(), mapping, r)
				if err != nil {
					writeAuthorizationDenial(w, http.StatusUnauthorized, "unauthenticated")
					return
				}
				principalID, decision, err := config.ServiceCredentials.AuthenticateServiceCredential(r.Context(), strings.TrimSpace(strings.TrimPrefix(authorization, "Bearer ")), Request{
					EnterpriseID: config.EnterpriseID, ApplicationInstanceID: config.InstanceID,
					Action: mapping.Action, ResourceType: resource.Type, ResourceID: resource.ID, ResourceVersion: resource.Version,
				})
				if err != nil || principalID == "" {
					writeAuthorizationDenial(w, http.StatusUnauthorized, "unauthenticated")
					return
				}
				if !decision.Allow {
					writeAuthorizationDenial(w, http.StatusForbidden, decision.Reason)
					return
				}
				value := AuthorizationContext{Surface: surface, Mapping: mapping, Principal: Principal{ID: principalID, Kind: "service"}, Resource: resource, Decision: decision}
				next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), authorizationContextKey{}, value)))
				return
			}
			if mapping.ActorSource != "product_session" || config.Principals == nil || config.Authorizer == nil || config.Resources == nil {
				writeAuthorizationDenial(w, http.StatusServiceUnavailable, "authorization_boundary_unavailable")
				return
			}
			principal, err := config.Principals.ResolveRequest(r.Context(), r)
			if err != nil {
				reason := "unauthenticated"
				status := http.StatusUnauthorized
				if errors.Is(err, ErrDualSessionConflict) {
					config.Principals.ClearAuthCookies(w)
					reason = "dual_session_conflict"
				} else if errors.Is(err, ErrLegacyAuthDisabled) {
					reason = "legacy_auth_disabled"
				} else if errors.Is(err, ErrProductIdentityMapping) {
					reason, status = "enterprise_identity_mapping_required", http.StatusForbidden
				} else if errors.Is(err, ErrProductIdentityUnavailable) {
					reason, status = "enterprise_product_identity_unavailable", http.StatusServiceUnavailable
				}
				writeAuthorizationDenial(w, status, reason)
				return
			}
			resource, err := config.Resources.ResolveHTTPResource(r.Context(), mapping, r)
			if err != nil {
				writeAuthorizationDenial(w, http.StatusNotFound, "resource_not_visible")
				return
			}
			decision, err := config.Authorizer.Authorize(r.Context(), Request{
				EnterpriseID: config.EnterpriseID, ApplicationInstanceID: config.InstanceID,
				PrincipalID: principal.ID, Action: mapping.Action, ResourceType: resource.Type,
				ResourceID: resource.ID, ResourceVersion: resource.Version,
			})
			if err != nil {
				writeAuthorizationDenial(w, http.StatusServiceUnavailable, ReasonUnavailable)
				return
			}
			if !decision.Allow {
				writeAuthorizationDenial(w, http.StatusForbidden, decision.Reason)
				return
			}
			if principal.Legacy && config.LegacyObserver != nil {
				if err := config.LegacyObserver.ObserveLegacySession(r.Context(), principal, surface); err != nil {
					writeAuthorizationDenial(w, http.StatusServiceUnavailable, "legacy_auth_audit_unavailable")
					return
				}
			}
			value := AuthorizationContext{Surface: surface, Mapping: mapping, Principal: principal, Resource: resource, Decision: decision}
			if principal.Legacy {
				w.Header().Set("Deprecation", "true")
				w.Header().Set("X-ApiMind-Legacy-Auth", "compat")
				if !principal.LegacyDeadline.IsZero() {
					w.Header().Set("Sunset", principal.LegacyDeadline.UTC().Format(http.TimeFormat))
				}
			}
			requestContext := context.WithValue(r.Context(), authorizationContextKey{}, value)
			requestContext = auth.WithAuthenticatedUserID(requestContext, principal.ProductUserID)
			next.ServeHTTP(w, r.WithContext(requestContext))
		})
	}
}

func writeAuthorizationDenial(w http.ResponseWriter, status int, reason string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"reason": reason})
}
