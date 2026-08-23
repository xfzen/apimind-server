package ecp

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"apimind/internal/domain"
	"apimind/pkg/yapi/password"
	"apimind/pkg/yapi/timeutil"
)

var (
	ErrProductIdentityUnavailable = errors.New("enterprise_product_identity_unavailable")
	ErrProductIdentityMapping     = errors.New("enterprise_identity_mapping_required")
)

type ProductIdentity struct {
	PrincipalID   string
	DisplayName   string
	Email         string
	LegacySubject string
}

type ProductUserLink struct {
	PrincipalID string    `bson:"principal_id"`
	UserID      int64     `bson:"user_id"`
	CreatedAt   time.Time `bson:"created_at"`
}

type ProductUserRepository interface {
	FindByID(context.Context, int64) (*domain.User, error)
	FindByEmail(context.Context, string) (*domain.User, error)
	Create(context.Context, *domain.User) error
}

type ProductUserLinkStore interface {
	FindByPrincipal(context.Context, string) (ProductUserLink, bool, error)
	Create(context.Context, ProductUserLink) error
}

type ProductIdentityBridge struct {
	users ProductUserRepository
	links ProductUserLinkStore
	mu    sync.Mutex
}

func NewProductIdentityBridge(users ProductUserRepository, links ProductUserLinkStore) *ProductIdentityBridge {
	return &ProductIdentityBridge{users: users, links: links}
}

func (b *ProductIdentityBridge) ResolveProductUser(ctx context.Context, identity ProductIdentity) (int64, error) {
	if b == nil || b.users == nil || b.links == nil || strings.TrimSpace(identity.PrincipalID) == "" {
		return 0, ErrProductIdentityUnavailable
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if link, found, err := b.links.FindByPrincipal(ctx, identity.PrincipalID); err != nil {
		return 0, fmt.Errorf("%w: %v", ErrProductIdentityUnavailable, err)
	} else if found {
		return b.resolveLinkedUser(ctx, link)
	}
	if strings.TrimSpace(identity.LegacySubject) != "" {
		userID, err := strconv.ParseInt(strings.TrimSpace(identity.LegacySubject), 10, 64)
		if err != nil || userID <= 0 {
			return 0, ErrProductIdentityMapping
		}
		user, err := b.users.FindByID(ctx, userID)
		if err != nil {
			return 0, fmt.Errorf("%w: %v", ErrProductIdentityUnavailable, err)
		}
		if user == nil {
			return 0, ErrProductIdentityMapping
		}
		return b.createLink(ctx, identity.PrincipalID, user.ID)
	}
	email := strings.ToLower(strings.TrimSpace(identity.Email))
	if email == "" {
		return 0, ErrProductIdentityMapping
	}
	if existing, err := b.users.FindByEmail(ctx, email); err != nil {
		return 0, fmt.Errorf("%w: %v", ErrProductIdentityUnavailable, err)
	} else if existing != nil {
		// An email collision never authorizes an implicit account merge.
		return 0, ErrProductIdentityMapping
	}
	salt, err := password.NewSalt()
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrProductIdentityUnavailable, err)
	}
	randomCredential := make([]byte, 32)
	if _, err := rand.Read(randomCredential); err != nil {
		return 0, fmt.Errorf("%w: %v", ErrProductIdentityUnavailable, err)
	}
	now := timeutil.NowUnixSeconds()
	username := strings.TrimSpace(identity.DisplayName)
	if username == "" {
		username = email
	}
	user := &domain.User{
		Username: username, Email: email, Passsalt: salt,
		Password: password.Hash(base64.RawURLEncoding.EncodeToString(randomCredential), salt),
		Study:    true, Role: "member", AddTime: now, UpTime: now, Type: "enterprise",
	}
	if err := b.users.Create(ctx, user); err != nil {
		return 0, fmt.Errorf("%w: %v", ErrProductIdentityUnavailable, err)
	}
	return b.createLink(ctx, identity.PrincipalID, user.ID)
}

func (b *ProductIdentityBridge) resolveLinkedUser(ctx context.Context, link ProductUserLink) (int64, error) {
	user, err := b.users.FindByID(ctx, link.UserID)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrProductIdentityUnavailable, err)
	}
	if user == nil {
		return 0, ErrProductIdentityMapping
	}
	return user.ID, nil
}

func (b *ProductIdentityBridge) createLink(ctx context.Context, principalID string, userID int64) (int64, error) {
	value := ProductUserLink{PrincipalID: principalID, UserID: userID, CreatedAt: time.Now().UTC()}
	if err := b.links.Create(ctx, value); err != nil {
		if current, found, findErr := b.links.FindByPrincipal(ctx, principalID); findErr == nil && found && current.UserID == userID {
			return userID, nil
		}
		return 0, fmt.Errorf("%w: %v", ErrProductIdentityUnavailable, err)
	}
	return userID, nil
}
