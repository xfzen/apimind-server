package ecp

import (
	"context"
	"testing"

	"apimind/internal/domain"
)

type productUsersFixture struct {
	byID    map[int64]*domain.User
	byEmail map[string]*domain.User
	nextID  int64
}

func (f *productUsersFixture) FindByID(_ context.Context, id int64) (*domain.User, error) {
	return f.byID[id], nil
}
func (f *productUsersFixture) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	return f.byEmail[email], nil
}
func (f *productUsersFixture) Create(_ context.Context, user *domain.User) error {
	f.nextID++
	user.ID = f.nextID
	if f.byID == nil {
		f.byID = make(map[int64]*domain.User)
	}
	if f.byEmail == nil {
		f.byEmail = make(map[string]*domain.User)
	}
	f.byID[user.ID], f.byEmail[user.Email] = user, user
	return nil
}

type productLinksFixture struct{ values map[string]ProductUserLink }

func (f *productLinksFixture) FindByPrincipal(_ context.Context, id string) (ProductUserLink, bool, error) {
	value, found := f.values[id]
	return value, found, nil
}
func (f *productLinksFixture) Create(_ context.Context, value ProductUserLink) error {
	if f.values == nil {
		f.values = make(map[string]ProductUserLink)
	}
	f.values[value.PrincipalID] = value
	return nil
}

func TestProductIdentityBridgeUsesExplicitLegacyMapping(t *testing.T) {
	users := &productUsersFixture{byID: map[int64]*domain.User{42: {ID: 42, Email: "legacy@example.com"}}}
	links := &productLinksFixture{}
	userID, err := NewProductIdentityBridge(users, links).ResolveProductUser(context.Background(), ProductIdentity{PrincipalID: "pri-1", LegacySubject: "42"})
	if err != nil || userID != 42 || links.values["pri-1"].UserID != 42 {
		t.Fatalf("uid=%d links=%+v err=%v", userID, links.values, err)
	}
}

func TestProductIdentityBridgeCreatesNonPasswordProductProjection(t *testing.T) {
	users := &productUsersFixture{nextID: 100}
	links := &productLinksFixture{}
	userID, err := NewProductIdentityBridge(users, links).ResolveProductUser(context.Background(), ProductIdentity{PrincipalID: "pri-new", DisplayName: "New Member", Email: "MEMBER@EXAMPLE.COM"})
	user := users.byID[userID]
	if err != nil || userID != 101 || user == nil || user.Type != "enterprise" || user.Email != "member@example.com" || user.Password == "" || user.Passsalt == "" {
		t.Fatalf("uid=%d user=%+v err=%v", userID, user, err)
	}
	if again, err := NewProductIdentityBridge(users, links).ResolveProductUser(context.Background(), ProductIdentity{PrincipalID: "pri-new"}); err != nil || again != userID {
		t.Fatalf("repeat uid=%d err=%v", again, err)
	}
}

func TestProductIdentityBridgeNeverLinksByEmail(t *testing.T) {
	users := &productUsersFixture{byEmail: map[string]*domain.User{"member@example.com": {ID: 7, Email: "member@example.com"}}}
	_, err := NewProductIdentityBridge(users, &productLinksFixture{}).ResolveProductUser(context.Background(), ProductIdentity{PrincipalID: "pri-new", Email: "member@example.com"})
	if err != ErrProductIdentityMapping {
		t.Fatalf("err=%v", err)
	}
}
