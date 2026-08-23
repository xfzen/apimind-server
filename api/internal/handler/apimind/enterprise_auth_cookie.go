package apimind

import (
	"net/http"
	"time"
)

const enterpriseLoginCookie = "_apimind_enterprise_login"

var enterpriseNow = time.Now

func setEnterpriseCookie(response http.ResponseWriter, name, value, path string, maxAge int, localMode bool, sameSite http.SameSite) {
	if maxAge < 1 {
		maxAge = 1
	}
	http.SetCookie(response, &http.Cookie{
		Name: name, Value: value, Path: path, MaxAge: maxAge, Expires: enterpriseNow().UTC().Add(time.Duration(maxAge) * time.Second),
		HttpOnly: true, Secure: !localMode, SameSite: sameSite,
	})
}

func clearEnterpriseCookie(response http.ResponseWriter, name, path string, localMode bool, sameSite http.SameSite) {
	http.SetCookie(response, &http.Cookie{
		Name: name, Value: "", Path: path, MaxAge: -1, Expires: time.Unix(1, 0).UTC(),
		HttpOnly: true, Secure: !localMode, SameSite: sameSite,
	})
}
