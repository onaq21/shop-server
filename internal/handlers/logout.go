package handlers

import (
	"net/http"
)

func (h *Handler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	const fn = "internal.handlers.Logout"

	http.SetCookie(w, &http.Cookie{
		Name: "auth_token",
		Value: "",
		Path: "/",
		HttpOnly: true,
		MaxAge: -1,
	})

	h.logger.Info("user logged out", "fn", fn)

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}