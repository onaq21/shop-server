package handlers

import (
	"net/http"
	"github.com/onaq21/shop-server/internal/product"
)

func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
	const fn = "internal.handlers.Home"

	query := `SELECT * FROM products ORDER BY id`

	rows, err := h.storage.DB.Query(query)
	if err != nil {
		h.logger.Error("Select db error", "fn", fn, "query", query, "err", err)
		http.Error(w, "Select db error: " + err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	products := make([]product.Product, 0)

	for rows.Next() {
		var product product.Product
		if err := rows.Scan(&product.ID, &product.Name, &product.Price); err != nil {
			h.logger.Error("Scan row error", "fn", fn, "err", err)
			http.Error(w, "Scan error: " + err.Error(), http.StatusInternalServerError)
			return
		}
		products = append(products, product)
	}

	if err = rows.Err(); err != nil {
		h.logger.Error("Rows iteration error", "fn", fn, "err", err)
		http.Error(w, "Error iterating over rows: " + err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.templates["home"].ExecuteTemplate(w, "base.html", products); err != nil {
		h.logger.Error("template execution error", "fn", fn, "err", err)
		http.Error(w, "Template execution error: " + err.Error(), http.StatusInternalServerError)
		return
	}

	h.logger.Info("HomeHandler executed successfully", "fn", fn, "products_count", len(products))
}