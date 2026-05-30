package auth

import (
	"net/http"
)

func AuthenticateRequest(r *http.Request) (int, error) {
	cookie, err := r.Cookie("auth_token")
	if err != nil {
		return 0, err
	}

	userID, err := ParseJWT(cookie.Value)
	if err != nil {
		return 0, err
	}
	
	return userID, nil
}