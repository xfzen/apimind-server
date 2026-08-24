package ecp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"apimind/internal/auth"
	"github.com/zeromicro/go-zero/core/logx"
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
			if mapping.ResourceResolver == "product_membership" {
				if principal.ProductUserID <= 0 {
					writeAuthorizationDenial(w, http.StatusForbidden, "enterprise_identity_mapping_required")
					return
				}
				serveAuthorizedProductRequest(config, next, w, r, surface, mapping, principal,
					Resource{Type: "instance", ID: config.InstanceID, Version: 1},
					Decision{Allow: true, Reason: "product_membership_scoped"})
				return
			}
			resource, err := config.Resources.ResolveHTTPResource(r.Context(), mapping, r)
			if err != nil {
				writeAuthorizationDenial(w, http.StatusNotFound, "resource_not_visible")
				return
			}
			decision, err := authorizeResourceHierarchy(r.Context(), config, principal, mapping, resource)
			if err != nil {
				writeAuthorizationDenial(w, http.StatusServiceUnavailable, ReasonUnavailable)
				return
			}
			if !decision.Allow {
				writeAuthorizationDenial(w, http.StatusForbidden, decision.Reason)
				return
			}
			serveAuthorizedProductRequest(config, next, w, r, surface, mapping, principal, resource, decision)
		})
	}
}

func authorizeResourceHierarchy(ctx context.Context, config HTTPAuthorizationConfig, principal Principal, mapping AuthorizationMapping, resource Resource) (Decision, error) {
	current := &resource
	seen := map[string]struct{}{}
	last := Decision{Reason: "policy_denied"}
	for depth := 0; current != nil && depth < 16; depth++ {
		key := current.Type + "\x00" + current.ID
		if _, exists := seen[key]; exists {
			return Decision{}, errors.New("resource ancestry cycle")
		}
		seen[key] = struct{}{}
		decision, err := config.Authorizer.Authorize(ctx, Request{
			EnterpriseID: config.EnterpriseID, ApplicationInstanceID: config.InstanceID,
			PrincipalID: principal.ID, Action: mapping.Action, ResourceType: current.Type,
			ResourceID: current.ID, ResourceVersion: current.Version,
		})
		if err != nil {
			return Decision{}, err
		}
		last = decision
		if decision.Allow {
			return decision, nil
		}
		current = current.Parent
	}
	if current != nil {
		return Decision{}, errors.New("resource ancestry exceeds limit")
	}
	return last, nil
}

func serveAuthorizedProductRequest(config HTTPAuthorizationConfig, next http.Handler, w http.ResponseWriter, r *http.Request, surface AuthorizationSurface, mapping AuthorizationMapping, principal Principal, resource Resource, decision Decision) {
	if principal.Legacy && config.LegacyObserver != nil {
		if err := config.LegacyObserver.ObserveLegacySession(r.Context(), principal, surface); err != nil {
			writeAuthorizationDenial(w, http.StatusServiceUnavailable, "legacy_auth_audit_unavailable")
			return
		}
	}
	if principal.Legacy {
		w.Header().Set("Deprecation", "true")
		w.Header().Set("X-ApiMind-Legacy-Auth", "compat")
		if !principal.LegacyDeadline.IsZero() {
			w.Header().Set("Sunset", principal.LegacyDeadline.UTC().Format(http.TimeFormat))
		}
	}
	value := AuthorizationContext{Surface: surface, Mapping: mapping, Principal: principal, Resource: resource, Decision: decision}
	requestContext := context.WithValue(r.Context(), authorizationContextKey{}, value)
	requestContext = auth.WithAuthenticatedUserID(requestContext, principal.ProductUserID)
	next.ServeHTTP(w, r.WithContext(requestContext))
}

func writeAuthorizationDenial(w http.ResponseWriter, status int, reason string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-ApiMind-Reason", reason)
	logx.Infof("enterprise authorization denied: status=%d reason=%s", status, reason)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"reason": reason})
}
