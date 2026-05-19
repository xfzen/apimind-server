package session

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

const (
	TokenCookieName = "_yapi_token"
	UIDCookieName   = "_yapi_uid"
)

type Claims struct {
	UID int64 `json:"uid"`
	jwt.RegisteredClaims
}

type Codec struct {
	ttl time.Duration
}

func NewCodec(ttl time.Duration) *Codec {
	return &Codec{ttl: ttl}
}

func (c *Codec) Issue(uid int64, passsalt string) (string, error) {
	return IssueToken(uid, passsalt, c.ttl)
}

func (c *Codec) Verify(token, passsalt string) (int64, error) {
	return VerifyToken(token, passsalt)
}

func IssueToken(uid int64, passsalt string, ttl time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UID: uid,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(passsalt))
}

func VerifyToken(tokenText, passsalt string) (int64, error) {
	claims := Claims{}
	token, err := jwt.ParseWithClaims(tokenText, &claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(passsalt), nil
	})
	if err != nil {
		return 0, err
	}
	if !token.Valid {
		return 0, errors.New("invalid token")
	}
	return claims.UID, nil
}
