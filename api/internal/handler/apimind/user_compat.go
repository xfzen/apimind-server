package apimind

import (
	"net/http"
	"strconv"
	"time"

	"apimind/api/internal/types"
	"apimind/internal/domain"
	usersvc "apimind/internal/service/user"
	"apimind/pkg/yapi/session"
)

func userInfo(u *domain.User) any {
	if u == nil {
		return nil
	}
	return types.UserInfo{
		Id:       u.ID,
		Username: u.Username,
		Role:     u.Role,
		Type:     u.Type,
		Study:    u.Study,
	}
}

func setYapiCookies(w http.ResponseWriter, cookies usersvc.CookieSet) {
	if cookies.Clear {
		clearYapiCookies(w)
		return
	}
	maxAge := int(cookies.TTL.Seconds())
	expires := time.Now().Add(cookies.TTL)
	http.SetCookie(w, &http.Cookie{
		Name:     session.TokenCookieName,
		Value:    cookies.Token,
		Path:     "/",
		MaxAge:   maxAge,
		Expires:  expires,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.SetCookie(w, &http.Cookie{
		Name:     session.UIDCookieName,
		Value:    strconv.FormatInt(cookies.UID, 10),
		Path:     "/",
		MaxAge:   maxAge,
		Expires:  expires,
		HttpOnly: false,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearYapiCookies(w http.ResponseWriter) {
	for _, name := range []string{session.TokenCookieName, session.UIDCookieName} {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			Expires:  time.Unix(0, 0),
			HttpOnly: name == session.TokenCookieName,
			SameSite: http.SameSiteLaxMode,
		})
	}
}
