package handlers

import (
	"errors"
	"net/http"
)

func getUserID(r *http.Request) (int, error) {
	userIDAny := r.Context().Value("user_id")

  userID, ok := userIDAny.(int)
  if !ok {
    return 0, errors.New("Unauthorized")
  }

	return userID, nil
}