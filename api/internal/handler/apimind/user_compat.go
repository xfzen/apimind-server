package apimind

import (
	"encoding/base64"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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
		YapiId:   u.ID,
		Id:       u.ID,
		Uid:      u.ID,
		Username: u.Username,
		Email:    u.Email,
		Role:     u.Role,
		Type:     u.Type,
		Study:    u.Study,
		AddTime:  u.AddTime,
		UpTime:   u.UpTime,
	}
}

func uidFromRequest(r *http.Request) (int64, bool) {
	for _, name := range []string{session.UIDCookieName, "_uid"} {
		cookie, err := r.Cookie(name)
		if err != nil || cookie.Value == "" {
			continue
		}
		uid, err := strconv.ParseInt(cookie.Value, 10, 64)
		if err == nil && uid > 0 {
			return uid, true
		}
	}
	return 0, false
}

func parseAvatarBasecode(input string) (basecode string, contentType string, ok bool) {
	input = strings.TrimSpace(input)
	for _, prefix := range []struct {
		value       string
		contentType string
	}{
		{value: "data:image/png;base64,", contentType: "image/png"},
		{value: "data:image/jpeg;base64,", contentType: "image/jpeg"},
	} {
		if strings.HasPrefix(input, prefix.value) {
			return strings.TrimPrefix(input, prefix.value), prefix.contentType, true
		}
	}
	return "", "", false
}

func decodeAvatarBasecode(input string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(input)
}

func defaultAvatarImage() ([]byte, string) {
	for _, path := range []string{
		filepath.Join("static", "image", "avatar.png"),
		filepath.Join("..", "yapi", "static", "image", "avatar.png"),
		filepath.Join("yapi", "static", "image", "avatar.png"),
	} {
		data, err := os.ReadFile(path)
		if err == nil && len(data) > 0 {
			return data, http.DetectContentType(data)
		}
	}
	return []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="128" height="128" viewBox="0 0 128 128"><rect width="128" height="128" rx="64" fill="#e5e9f0"/><circle cx="64" cy="48" r="24" fill="#8b95a5"/><path d="M24 112c6-24 22-36 40-36s34 12 40 36" fill="#8b95a5"/></svg>`), "image/svg+xml"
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
