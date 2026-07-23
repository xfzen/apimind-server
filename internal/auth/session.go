package auth

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"apimind/internal/domain"
	"apimind/pkg/yapi/session"
)

var ErrUnauthenticated = errors.New("unauthenticated")

type UserLookup interface {
	FindByID(ctx context.Context, id int64) (*domain.User, error)
}

func UserFromRequest(ctx context.Context, r *http.Request, codec *session.Codec, users UserLookup) (*domain.User, error) {
	if codec == nil || users == nil {
		return nil, ErrUnauthenticated
	}
	uidCookie, err := r.Cookie(session.UIDCookieName)
	if err != nil {
		return nil, ErrUnauthenticated
	}
	tokenCookie, err := r.Cookie(session.TokenCookieName)
	if err != nil {
		return nil, ErrUnauthenticated
	}
	uid, err := strconv.ParseInt(uidCookie.Value, 10, 64)
	if err != nil || uid <= 0 {
		return nil, ErrUnauthenticated
	}
	user, err := users.FindByID(ctx, uid)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrUnauthenticated
	}
	tokenUID, err := codec.Verify(tokenCookie.Value, user.Passsalt)
	if err != nil || tokenUID != uid {
		return nil, ErrUnauthenticated
	}
	return user, nil
}
