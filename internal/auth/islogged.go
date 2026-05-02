package auth

import (
	"net/http"
)

func UserIsLoggedIn(r *http.Request) bool {
	cookie, err := r.Cookie("auth_token")
	if err != nil {
		return false
	}

	_, err = ParseJWT(cookie.Value)
	if err != nil {
		return false
	}
	return true
}