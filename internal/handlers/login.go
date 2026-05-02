package handlers

import (
	"regexp"
	"net/http"
	"database/sql"
	"golang.org/x/crypto/bcrypt"
	"github.com/onaq21/shop-server/internal/auth"
)

func (h *Handler) ShowLoginFormHandler(w http.ResponseWriter, r *http.Request) {
	const fn = "internal.handlers.LoginForm"

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.templates["login"].ExecuteTemplate(w, "base.html", nil); err != nil {
		h.logger.Error("template execution error", "fn", fn, "err", err)
		http.Error(w, "Template execution error: " + err.Error(), http.StatusInternalServerError)
		return
	}

	h.logger.Info("ShowLoginForm executed successfully", "fn", fn)
}

func (h *Handler) LoginUserHandler(w http.ResponseWriter, r *http.Request) {
	const fn = "internal.handlers.LoginUser"

	if err := r.ParseForm(); err != nil {
		h.logger.Error("Failed to parse form", "fn", fn, "err", err)
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	email := r.FormValue("email")
	if email == "" {
		h.logger.Error("Missing required field 'email'", "fn", fn)
    http.Error(w, "Field 'email' is required", http.StatusBadRequest)
    return
	}

	pattern := regexp.MustCompile(`^[\w.+-]+@[a-z]{2,8}\.[a-z]{2,8}$`)
	if !pattern.MatchString(email) {
    h.logger.Error("Invalid email format", "fn", fn, "email", email)
    http.Error(w, "Invalid email address", http.StatusBadRequest)
    return
	}

	query := `SELECT id, password_hash FROM users WHERE email = ?`

	row := h.storage.DB.QueryRow(query, email)

	var (
		id int
		pass_hash string
	)

	if err := row.Scan(&id, &pass_hash); err != nil {
		if err == sql.ErrNoRows {
			h.logger.Error("Invalid email", "fn", fn, "err", err)
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		} else {
			h.logger.Error("Query error", "fn", fn, "query", query,"err", err)
			http.Error(w, "Query error: " + err.Error(), http.StatusInternalServerError)
		}
		return
	}

	password := r.FormValue("password")
	if password == "" {
		h.logger.Error("Missing required field 'password'", "fn", fn)
    http.Error(w, "Field 'password' is required", http.StatusBadRequest)
    return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(pass_hash), []byte(password)); err != nil {
		h.logger.Warn("invalid login attempt", "fn", fn, "email", email, "err", err)
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
    return
	}

	token, err := auth.GenerateJWT(id)
	if err != nil {
		h.logger.Error("failed to generate JWT", "fn", fn, "err", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name: "auth_token",
		Value: token,
		Path: "/",
		HttpOnly: true,
		MaxAge: 86_400,
	})

	h.logger.Info("User login successfully", "fn", fn, "user_id", id, "email", email)
	
	http.Redirect(w, r, "/", http.StatusSeeOther)
	h.logger.Info("Redirect success", "fn", fn)
}