package auth

import (
	"fmt"
	"time"
	"github.com/golang-jwt/jwt/v5" 
)

var jwtSecret []byte

func InitJWT(secret string) {
  jwtSecret = []byte(secret)
}

func GenerateJWT(userID int) (string, error) {
	const fn = "internal.auth.GeterateJWT"

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", fmt.Errorf("%s: %w", fn, err)
	}

	return tokenString, nil
}

func ParseJWT(tokenString string) (int, error) {
	const fn = "internal.auth.ParseJWT"

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return jwtSecret, nil
	})
	if err != nil {
		return 0, fmt.Errorf("%s: parse error: %w", fn, err)
	}
	if !token.Valid {
		return 0, fmt.Errorf("%s: token is invalid", fn)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, fmt.Errorf("%s: invalid claims", fn)
	}

	exp, ok := claims["exp"].(float64)
	if !ok {
		return 0, fmt.Errorf("%s: exp not found", fn)
	}
	if int64(exp) < time.Now().Unix() {
		return 0, fmt.Errorf("%s: token expired", fn)
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		return 0, fmt.Errorf("%s: user_id not found or invalid", fn)
	}

	return int(userID), nil
}