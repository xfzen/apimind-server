package ecp

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

type HTTPResourceResolver interface {
	ResolveHTTPResource(context.Context, AuthorizationMapping, *http.Request) (Resource, error)
}

type ServiceCredentialAuthorizer interface {
	AuthenticateServiceCredential(context.Context, string, Request) (string, Decision, error)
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
				writeAuthorizationDenial(w, http.StatusUnauthorized, "unauthenticated")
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
			value := AuthorizationContext{Surface: surface, Mapping: mapping, Principal: principal, Resource: resource, Decision: decision}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), authorizationContextKey{}, value)))
		})
	}
}

func writeAuthorizationDenial(w http.ResponseWriter, status int, reason string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"reason": reason})
}
