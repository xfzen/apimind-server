package legacyauth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"apimind/internal/domain"
	"apimind/pkg/yapi/session"
	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type legacyUserLookup struct{ user *domain.User }

func (s legacyUserLookup) FindByID(context.Context, int64) (*domain.User, error) { return s.user, nil }

type mappingClientFixture struct{ source, subject string }

func (c *mappingClientFixture) ResolveLegacyIdentity(_ context.Context, source, subject string) (connectorv1.LegacyIdentityResolution, error) {
	c.source, c.subject = source, subject
	return connectorv1.LegacyIdentityResolution{PrincipalID: "principal-1"}, nil
}

func TestMigrationResolverVerifiesLegacyCookieBeforeMapping(t *testing.T) {
	codec := session.NewCodec(time.Hour)
	user := &domain.User{ID: 42, Passsalt: "salt"}
	token, err := codec.Issue(user.ID, user.Passsalt)
	if err != nil {
		t.Fatal(err)
	}
	client := &mappingClientFixture{}
	resolver := NewMigrationResolver(codec, legacyUserLookup{user: user}, client)
	request := httptest.NewRequest("GET", "/", nil)
	request.AddCookie(newCookie(session.UIDCookieName, "42"))
	request.AddCookie(newCookie(session.TokenCookieName, token))
	principal, err := resolver.ResolveLegacyPrincipal(context.Background(), request)
	if err != nil || principal.PrincipalID != "principal-1" || principal.UserID != 42 || client.source != LegacySourceYAPIUserID || client.subject != "42" {
		t.Fatalf("principal=%+v source=%q subject=%q err=%v", principal, client.source, client.subject, err)
	}
}

func newCookie(name, value string) *http.Cookie { return &http.Cookie{Name: name, Value: value} }
