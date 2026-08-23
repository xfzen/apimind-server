package ecp

import (
	"context"
	"errors"
	"net/http"
	"time"

	"apimind/internal/ecp/legacyauth"
	yapisession "apimind/pkg/yapi/session"
	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

var (
	ErrEnterpriseDisabled  = errors.New("enterprise mode disabled")
	ErrUnauthenticated     = errors.New("enterprise session unauthenticated")
	ErrLegacyAuthDisabled  = errors.New("legacy_auth_disabled")
	ErrDualSessionConflict = errors.New("dual_session_conflict")
)

type SessionResolverClient interface {
	ResolveSession(context.Context, string) (connectorv1.SessionResolution, error)
}

type SessionRevokerClient interface {
	RevokeProductSession(context.Context, string) error
}

type LegacyPrincipalResolver interface {
	ResolveLegacyPrincipal(context.Context, *http.Request) (legacyauth.ResolvedPrincipal, error)
}

type ProductUserResolver interface {
	ResolveProductUser(context.Context, ProductIdentity) (int64, error)
}

type Principal struct {
	ID               string
	Kind             string
	ExpiresAt        time.Time
	LifecycleVersion uint64
	Legacy           bool
	LegacyDeadline   time.Time
	ProductUserID    int64
}

type PrincipalResolver struct {
	enabled      bool
	cookieName   string
	client       SessionResolverClient
	now          func() time.Time
	legacyPolicy *legacyauth.Policy
	legacy       LegacyPrincipalResolver
	productUsers ProductUserResolver
}

func (r *PrincipalResolver) SetProductIdentityBridge(bridge ProductUserResolver) {
	if r != nil {
		r.productUsers = bridge
	}
}

func (r *PrincipalResolver) SetLegacyCompatibility(policy *legacyauth.Policy, resolver LegacyPrincipalResolver) {
	if r != nil {
		r.legacyPolicy, r.legacy = policy, resolver
	}
}

func NewPrincipalResolver(enabled bool, cookieName string, client SessionResolverClient) *PrincipalResolver {
	if cookieName == "" {
		cookieName = "_apimind_enterprise_session"
	}
	return &PrincipalResolver{enabled: enabled, cookieName: cookieName, client: client, now: time.Now}
}

func (r *PrincipalResolver) ResolveRequest(ctx context.Context, request *http.Request) (Principal, error) {
	if r == nil || !r.enabled {
		return Principal{}, ErrEnterpriseDisabled
	}
	if request == nil || r.client == nil {
		return Principal{}, ErrUnauthenticated
	}
	productCookie, productErr := request.Cookie(r.cookieName)
	productPresent := productErr == nil && productCookie.Value != ""
	legacyPresent := hasCookie(request, yapisession.UIDCookieName) || hasCookie(request, yapisession.TokenCookieName)
	decision := legacyauth.Decision{Reason: legacyauth.ReasonLegacyAuthDisabled}
	if r.legacyPolicy != nil {
		decision = r.legacyPolicy.AllowLegacyAuthentication()
	}
	var product Principal
	if productPresent {
		value, err := r.client.ResolveSession(ctx, productCookie.Value)
		if err != nil || value.PrincipalID == "" || value.Revoked || !r.now().UTC().Before(value.ExpiresAt.UTC()) {
			return Principal{}, ErrUnauthenticated
		}
		product = Principal{ID: value.PrincipalID, Kind: "human", ExpiresAt: value.ExpiresAt, LifecycleVersion: value.LifecycleVersion}
		if r.productUsers != nil {
			userID, resolveErr := r.productUsers.ResolveProductUser(ctx, ProductIdentity{PrincipalID: value.PrincipalID, DisplayName: value.DisplayName, Email: value.Email, LegacySubject: value.LegacySubject})
			if resolveErr != nil {
				return Principal{}, resolveErr
			}
			product.ProductUserID = userID
		}
	}
	if legacyPresent && decision.Allow {
		if r.legacy == nil {
			return Principal{}, ErrUnauthenticated
		}
		legacy, err := r.legacy.ResolveLegacyPrincipal(ctx, request)
		if err != nil || legacy.PrincipalID == "" || legacy.UserID <= 0 {
			if productPresent {
				r.revokeProduct(ctx, productCookie.Value)
				return Principal{}, ErrDualSessionConflict
			}
			return Principal{}, ErrUnauthenticated
		}
		if productPresent {
			if product.ID != legacy.PrincipalID || (product.ProductUserID > 0 && product.ProductUserID != legacy.UserID) {
				r.revokeProduct(ctx, productCookie.Value)
				return Principal{}, ErrDualSessionConflict
			}
			product.Legacy, product.LegacyDeadline = true, decision.Deadline
			return product, nil
		}
		return Principal{ID: legacy.PrincipalID, Kind: "human", ProductUserID: legacy.UserID, Legacy: true, LegacyDeadline: decision.Deadline}, nil
	}
	if productPresent {
		return product, nil
	}
	if legacyPresent {
		return Principal{}, ErrLegacyAuthDisabled
	}
	return Principal{}, ErrUnauthenticated
}

func (r *PrincipalResolver) revokeProduct(ctx context.Context, token string) {
	if revoker, ok := r.client.(SessionRevokerClient); ok {
		_ = revoker.RevokeProductSession(ctx, token)
	}
}

func hasCookie(request *http.Request, name string) bool {
	cookie, err := request.Cookie(name)
	return err == nil && cookie.Value != ""
}

func (r *PrincipalResolver) ClearAuthCookies(response http.ResponseWriter) {
	if r == nil {
		return
	}
	for _, name := range []string{r.cookieName, yapisession.TokenCookieName, yapisession.UIDCookieName} {
		http.SetCookie(response, &http.Cookie{Name: name, Value: "", Path: "/", MaxAge: -1, Expires: time.Unix(1, 0).UTC(), HttpOnly: name != yapisession.UIDCookieName, SameSite: http.SameSiteStrictMode})
	}
}
