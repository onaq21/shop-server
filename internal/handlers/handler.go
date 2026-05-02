package handlers

import (
	"log/slog"
	"html/template"
	"github.com/onaq21/shop-server/internal/storage/sqlite"
)

type Handler struct {
	storage *sqlite.Storage
	logger *slog.Logger
	templates map[string]*template.Template
}

func NewHandler(storage *sqlite.Storage, logger *slog.Logger, templates map[string]*template.Template) *Handler {
	return &Handler{storage, logger, templates}
}