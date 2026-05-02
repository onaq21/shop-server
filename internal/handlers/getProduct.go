package handlers

import (
	"net/http"
	"database/sql"
	"github.com/onaq21/shop-server/internal/product"
)

func (h *Handler) ShowEditProductFormHandler(w http.ResponseWriter, r *http.Request) {
	const fn = "internal.handlers.EditProductForm"

	query := `SELECT * FROM products WHERE id = ?`
	id := r.PathValue("id")

	row := h.storage.DB.QueryRow(query, id)

	var product product.Product

	if err := row.Scan(&product.ID, &product.Name, &product.Price); err != nil {
		if err == sql.ErrNoRows {
			h.logger.Error("Product not found", "fn", fn, "product_id", id)
			http.Error(w, "Product not found", http.StatusNotFound)
		} else {
			h.logger.Error("Query error", "fn", fn, "query", query, "product_id", id, "err", err)
			http.Error(w, "Query error: " + err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.templates["edit"].ExecuteTemplate(w, "base.html", product); err != nil {
		h.logger.Error("template execution error", "fn", fn, "err", err)
		http.Error(w, "Template execution error: " + err.Error(), http.StatusInternalServerError)
		return
	}

	h.logger.Info("ShowEditProductFormHandler executed successfully", "fn", fn, "product_id", product.ID)
}