package handlers

import (
  "regexp"
  "strings"
  "net/http"
  "golang.org/x/crypto/bcrypt"
)

type RegisterPageData struct {
  Error string
}

func (h *Handler) ShowRegisterFormHandler(w http.ResponseWriter, r *http.Request) {
  const fn = "internal.handlers.RegisterForm"

  w.Header().Set("Content-Type", "text/html; charset=utf-8")
  if err := h.templates["register"].ExecuteTemplate(w, "base.html", RegisterPageData{}); err != nil {
    h.logger.Error("template execution error", "fn", fn, "err", err)
    http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
    return
  }

  h.logger.Info("ShowRegisterForm executed successfully", "fn", fn)
}

func (h *Handler) renderRegisterError(w http.ResponseWriter, msg string) {
  w.Header().Set("Content-Type", "text/html; charset=utf-8")
  w.WriteHeader(http.StatusBadRequest)
  h.templates["register"].ExecuteTemplate(w, "base.html", RegisterPageData{Error: msg})
}

func (h *Handler) RegisterUserHandler(w http.ResponseWriter, r *http.Request) {
  const fn = "internal.handlers.RegisterUser"

  if err := r.ParseForm(); err != nil {
    h.logger.Error("Failed to parse form", "fn", fn, "err", err)
    http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
    return
  }

  email := r.FormValue("email")
  if email == "" {
    h.renderRegisterError(w, "Email is required")
    return
  }

  pattern := regexp.MustCompile(`^[\w.+-]+@[a-z]{2,8}\.[a-z]{2,8}$`)
  if !pattern.MatchString(email) {
    h.renderRegisterError(w, "Invalid email address")
    return
  }

  password := r.FormValue("password")
  if password == "" {
    h.renderRegisterError(w, "Password is required")
    return
  }

  hashBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
  if err != nil {
    h.logger.Error("Generate hash error", "fn", fn, "err", err)
    http.Error(w, "Generate hash error", http.StatusInternalServerError)
    return
  }

  query := `INSERT INTO users (email, password_hash) VALUES (?, ?)`
  res, err := h.storage.DB.Exec(query, email, string(hashBytes))
  if err != nil {
    if strings.Contains(err.Error(), "UNIQUE constraint failed") {
      h.logger.Error("This email already exists", "fn", fn, "email", email)
      h.renderRegisterError(w, "This email already exists")
      return
    }
    h.logger.Error("Insert query error", "fn", fn, "err", err)
    http.Error(w, "Insert query error: "+err.Error(), http.StatusInternalServerError)
    return
  }

  id, err := res.LastInsertId()
  if err != nil {
    h.logger.Error("Failed to get last insert id", "fn", fn, "err", err)
    return
  }

  h.logger.Info("User registered successfully", "fn", fn, "user_id", id, "email", email)
  http.Redirect(w, r, "/login", http.StatusSeeOther)
}