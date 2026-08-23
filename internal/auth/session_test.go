package auth

import (
	"context"
	"net/http/httptest"
	"testing"

	"apimind/internal/domain"
)

type userLookupFunc func(context.Context, int64) (*domain.User, error)

func (f userLookupFunc) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	return f(ctx, id)
}

func TestUserFromRequestAcceptsAuthorizedEnterpriseUserContext(t *testing.T) {
	ctx := WithAuthenticatedUserID(context.Background(), 42)
	user, err := UserFromRequest(ctx, httptest.NewRequest("GET", "/", nil), nil, userLookupFunc(func(_ context.Context, id int64) (*domain.User, error) {
		return &domain.User{ID: id, Username: "member"}, nil
	}))
	if err != nil || user.ID != 42 {
		t.Fatalf("user=%+v err=%v", user, err)
	}
}
