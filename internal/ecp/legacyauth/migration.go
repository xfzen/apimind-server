package legacyauth

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"apimind/internal/auth"
	"apimind/pkg/yapi/session"
	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

const LegacySourceYAPIUserID = "yapi_user_id"

type MappingClient interface {
	ResolveLegacyIdentity(context.Context, string, string) (connectorv1.LegacyIdentityResolution, error)
}

type ResolvedPrincipal struct {
	PrincipalID string
	UserID      int64
}

type MigrationResolver struct {
	sessions *session.Codec
	users    auth.UserLookup
	client   MappingClient
}

func NewMigrationResolver(sessions *session.Codec, users auth.UserLookup, client MappingClient) *MigrationResolver {
	return &MigrationResolver{sessions: sessions, users: users, client: client}
}

func (r *MigrationResolver) ResolveLegacyPrincipal(ctx context.Context, request *http.Request) (ResolvedPrincipal, error) {
	if r == nil || r.sessions == nil || r.users == nil || r.client == nil || request == nil {
		return ResolvedPrincipal{}, fmt.Errorf("legacy_auth_unavailable")
	}
	user, err := auth.UserFromRequest(ctx, request, r.sessions, r.users)
	if err != nil || user == nil || user.ID <= 0 {
		return ResolvedPrincipal{}, fmt.Errorf("legacy_session_invalid")
	}
	resolution, err := r.client.ResolveLegacyIdentity(ctx, LegacySourceYAPIUserID, strconv.FormatInt(user.ID, 10))
	if err != nil {
		return ResolvedPrincipal{}, fmt.Errorf("legacy_identity_unmapped: %w", err)
	}
	if resolution.PrincipalID == "" {
		return ResolvedPrincipal{}, fmt.Errorf("legacy_identity_unmapped")
	}
	return ResolvedPrincipal{PrincipalID: resolution.PrincipalID, UserID: user.ID}, nil
}
