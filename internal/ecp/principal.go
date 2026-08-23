package ecp

import (
	"context"
	"errors"
	"net/http"
	"time"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

var (
	ErrEnterpriseDisabled = errors.New("enterprise mode disabled")
	ErrUnauthenticated    = errors.New("enterprise session unauthenticated")
)

type SessionResolverClient interface {
	ResolveSession(context.Context, string) (connectorv1.SessionResolution, error)
}

type Principal struct {
	ID               string
	Kind             string
	ExpiresAt        time.Time
	LifecycleVersion uint64
}

type PrincipalResolver struct {
	enabled    bool
	cookieName string
	client     SessionResolverClient
	now        func() time.Time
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
	cookie, err := request.Cookie(r.cookieName)
	if err != nil || cookie.Value == "" {
		return Principal{}, ErrUnauthenticated
	}
	value, err := r.client.ResolveSession(ctx, cookie.Value)
	if err != nil || value.PrincipalID == "" || value.Revoked || !r.now().UTC().Before(value.ExpiresAt.UTC()) {
		return Principal{}, ErrUnauthenticated
	}
	return Principal{ID: value.PrincipalID, Kind: "human", ExpiresAt: value.ExpiresAt, LifecycleVersion: value.LifecycleVersion}, nil
}
