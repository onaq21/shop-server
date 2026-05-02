package handlers

import (
	"net/http"
	"strconv"
)

func (h *Handler) UpdateProductHandler(w http.ResponseWriter, r *http.Request) {
	const fn = "internal.handlers.UpdateProduct"

	id := r.PathValue("id")

	if err := r.ParseForm(); err != nil {
		h.logger.Error("Failed to parse form", "fn", fn, "err", err)
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	if name == "" {
		h.logger.Error("Missing required field 'name'", "fn", fn)
    http.Error(w, "Field 'name' is required", http.StatusBadRequest)
    return
	}

	priceString := r.FormValue("price")
	if priceString == "" {
		h.logger.Error("Missing required field 'price'", "fn", fn)
    http.Error(w, "Field 'price' is required", http.StatusBadRequest)
    return
	}

	price, err := strconv.Atoi(priceString)
	if err != nil {
		h.logger.Error("invalid price value", "fn", fn, "price", priceString, "err", err)
		http.Error(w, "Price must be a positive integer", http.StatusBadRequest)
		return
	}

	if price <= 0 {
		h.logger.Error("price must be greater than 0", "fn", fn, "price", price)
		http.Error(w, "Price must be greater than 0", http.StatusBadRequest)
		return
	}

	query := `UPDATE products SET name = ?, price = ? WHERE id = ?`

	res, err := h.storage.DB.Exec(query, name, price, id)
	if err != nil {
		h.logger.Error("Update error", "fn", fn, "query", query, "err", err)
		http.Error(w, "Update error", http.StatusInternalServerError)
		return
	}

	rows, err := res.RowsAffected()
	if err != nil {
		h.logger.Error("RowsAffected error", "fn", fn, "product_id", id, "err", err)
		http.Error(w, "RowsAffected error: " + err.Error(), http.StatusInternalServerError)
		return
	}

	if rows == 0 {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	h.logger.Info("Product updated successfully", "fn", fn, "product_id", id)

	http.Redirect(w, r, "/", http.StatusSeeOther)
	h.logger.Info("Redirect success", "fn", fn)
}