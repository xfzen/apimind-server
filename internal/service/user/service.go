package user

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"apimind/internal/auth"
	"apimind/internal/domain"
	"apimind/pkg/yapi/password"
	"apimind/pkg/yapi/session"
	"apimind/pkg/yapi/timeutil"
)

const (
	ErrCodeOK            = int64(0)
	ErrCodeUnauth        = int64(40011)
	ErrCodeBadRequest    = int64(400)
	ErrCodeLoginFailed   = int64(400)
	ErrCodeDuplicateUser = int64(40022)
)

type Repository interface {
	auth.UserLookup
	CountByEmail(ctx context.Context, email string) (int64, error)
	Create(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
}

type Service struct {
	Users           Repository
	Sessions        *session.Codec
	RegisterEnabled bool
	LDAPEnabled     bool
	TokenTTL        time.Duration
}

type Result struct {
	ErrCode int64
	ErrMsg  string
	User    *domain.User
}

type CookieSet struct {
	Token string
	UID   int64
	TTL   time.Duration
	Clear bool
}

type RegisterInput struct {
	Email    string
	Password string
	Username string
}

type LoginInput struct {
	Email    string
	Password string
}

func (s *Service) Status(ctx context.Context, r *http.Request) (Result, error) {
	current, err := auth.UserFromRequest(ctx, r, s.Sessions, s.Users)
	if err != nil {
		if errors.Is(err, auth.ErrUnauthenticated) {
			return Result{ErrCode: ErrCodeUnauth, ErrMsg: "请登录..."}, nil
		}
		return Result{}, err
	}
	return Result{ErrCode: ErrCodeOK, ErrMsg: "成功！", User: current}, nil
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (Result, CookieSet, error) {
	if !s.RegisterEnabled {
		return Result{ErrCode: ErrCodeBadRequest, ErrMsg: "禁止注册"}, CookieSet{}, nil
	}
	input.Email = strings.TrimSpace(input.Email)
	input.Username = strings.TrimSpace(input.Username)
	if input.Email == "" || input.Password == "" || input.Username == "" {
		return Result{ErrCode: ErrCodeBadRequest, ErrMsg: "请求参数不完整"}, CookieSet{}, nil
	}
	count, err := s.Users.CountByEmail(ctx, input.Email)
	if err != nil {
		return Result{}, CookieSet{}, err
	}
	if count > 0 {
		return Result{ErrCode: ErrCodeDuplicateUser, ErrMsg: "已存在的用户"}, CookieSet{}, nil
	}
	salt, err := password.NewSalt()
	if err != nil {
		return Result{}, CookieSet{}, err
	}
	now := timeutil.NowUnixSeconds()
	u := &domain.User{
		Username: input.Username,
		Password: password.Hash(input.Password, salt),
		Email:    input.Email,
		Passsalt: salt,
		Study:    false,
		Role:     "member",
		AddTime:  now,
		UpTime:   now,
		Type:     "site",
	}
	if err := s.Users.Create(ctx, u); err != nil {
		return Result{}, CookieSet{}, err
	}
	cookies, err := s.issueCookies(u)
	if err != nil {
		return Result{}, CookieSet{}, err
	}
	return Result{ErrCode: ErrCodeOK, ErrMsg: "成功！", User: u}, cookies, nil
}

func (s *Service) EnsureDefaultUser(ctx context.Context, input RegisterInput) error {
	input.Email = strings.TrimSpace(input.Email)
	input.Username = strings.TrimSpace(input.Username)
	if input.Email == "" || input.Username == "" || input.Password == "" {
		return nil
	}
	count, err := s.Users.CountByEmail(ctx, input.Email)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	salt, err := password.NewSalt()
	if err != nil {
		return err
	}
	now := timeutil.NowUnixSeconds()
	return s.Users.Create(ctx, &domain.User{
		Username: input.Username,
		Password: password.Hash(input.Password, salt),
		Email:    input.Email,
		Passsalt: salt,
		Study:    true,
		Role:     "admin",
		AddTime:  now,
		UpTime:   now,
		Type:     "site",
	})
}

func (s *Service) Login(ctx context.Context, input LoginInput) (Result, CookieSet, error) {
	email := strings.TrimSpace(input.Email)
	if email == "" || input.Password == "" {
		return Result{ErrCode: ErrCodeBadRequest, ErrMsg: "请求参数不完整"}, CookieSet{}, nil
	}
	u, err := s.Users.FindByEmail(ctx, email)
	if err != nil {
		return Result{}, CookieSet{}, err
	}
	if u == nil || !password.Verify(input.Password, u.Passsalt, u.Password) {
		return Result{ErrCode: ErrCodeLoginFailed, ErrMsg: "用户名或密码错误"}, CookieSet{}, nil
	}
	cookies, err := s.issueCookies(u)
	if err != nil {
		return Result{}, CookieSet{}, err
	}
	return Result{ErrCode: ErrCodeOK, ErrMsg: "成功！", User: u}, cookies, nil
}

func (s *Service) Logout() CookieSet {
	return CookieSet{Clear: true}
}

func (s *Service) issueCookies(u *domain.User) (CookieSet, error) {
	ttl := s.TokenTTL
	if ttl <= 0 {
		ttl = 30 * 24 * time.Hour
	}
	token, err := s.Sessions.Issue(u.ID, u.Passsalt)
	if err != nil {
		return CookieSet{}, err
	}
	return CookieSet{Token: token, UID: u.ID, TTL: ttl}, nil
}
