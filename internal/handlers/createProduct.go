package handlers

import (
	"strings"
	"strconv"
	"net/http"
)

func (h *Handler) CreateProductHandler(w http.ResponseWriter, r *http.Request) {
	const fn = "internal.handlers.Create"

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

	query := `INSERT INTO products (name, price) VALUES (?, ?)`

	res, err := h.storage.DB.Exec(query, name, price)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			h.logger.Error("product with this name already exists", "fn", fn, "task_name", name)
			http.Error(w, "Product with this name already exists", http.StatusBadRequest)
			return
		}

		h.logger.Error("Insert query error", "fn", fn, "query", query, "err", err)
		http.Error(w, "Insert query error: " + err.Error(), http.StatusInternalServerError)
		return
	}

	id, err := res.LastInsertId()
	if err != nil {
		h.logger.Error("Failed to get last insert id", "fn", fn, "err", err)
		return
	}

	h.logger.Info("product created successfully", "fn", fn, "product_id", id, "product_name", name)
	
	http.Redirect(w, r, "/", http.StatusSeeOther)
	h.logger.Info("Redirect success", "fn", fn)
}