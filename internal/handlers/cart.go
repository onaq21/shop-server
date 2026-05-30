package handlers

import (
	"net/http"
	"strconv"
	"errors"
	"github.com/onaq21/shop-server/internal/product"
)

type CartPageData struct {
	Items []product.Product
	Total int
}

func (h *Handler) CartHandler(w http.ResponseWriter, r *http.Request) {
	const fn = "internal.handlers.Cart"

	query := `SELECT products.*, cart_items.quantity FROM cart_items
						JOIN products ON products.id = cart_items.product_id
						WHERE cart_items.user_id = ?`

	userID, err := getUserID(r)
	if err != nil {
		h.logger.Error("Unauthorized user", "fn", fn, "err", err)
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	rows, err := h.storage.DB.Query(query, userID)
	if err != nil {
		h.logger.Error("Select db error", "fn", fn, "query", query, "err", err)
		http.Error(w, "Select db error: " + err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	products := make([]product.Product, 0)

	for rows.Next() {
		var product product.Product
		if err := rows.Scan(&product.ID, &product.Name, &product.Price, &product.Quantity); err != nil {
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

	total := 0
	for _, p := range products {
		total += p.Price * p.Quantity
	}

	data := CartPageData{
		Items: products,
		Total: total,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.templates["cart"].ExecuteTemplate(w, "base.html", data); err != nil {
		h.logger.Error("template execution error", "fn", fn, "err", err)
		http.Error(w, "Template execution error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	h.logger.Info("CartHandler executed successfully", "fn", fn, "products_count", len(products))
}


func (h *Handler) AddToCartHandler(w http.ResponseWriter, r *http.Request) {
	const fn = "internal.handlers.AddToCart"

	if err := r.ParseForm(); err != nil {
		h.logger.Error("Failed to parse form", "fn", fn, "err", err)
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	productID, err := getProductID(r)
	if err != nil {
		h.logger.Error("Invalid product_id", "fn", fn, "err", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userID, err := getUserID(r)
	if err != nil {
		h.logger.Error("Unauthorized user", "fn", fn, "err", err)
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	query := `INSERT INTO cart_items (user_id, product_id, quantity)
						VALUES (?, ?, 1)
						ON CONFLICT(user_id, product_id)
						DO UPDATE SET quantity = quantity + 1`

	_, err = h.storage.DB.Exec(query, userID, productID)
	if err != nil {
		h.logger.Error("Failed to upsert cart item", "fn", fn, "user_id", userID, "product_id", productID, "query", query, "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	h.logger.Info("AddToCartHandler executed successfully", "fn", fn, "user_id", userID, "product_id", productID)
	redirectBack(w, r)
}


func (h *Handler) IncreaseCartItemHandler(w http.ResponseWriter, r *http.Request) {
	const fn = "internal.handlers.IncreaseCart"

	if err := r.ParseForm(); err != nil {
		h.logger.Error("Failed to parse form", "fn", fn, "err", err)
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	productID, err := getProductID(r)
	if err != nil {
		h.logger.Error("Invalid product_id", "fn", fn, "err", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userID, err := getUserID(r)
	if err != nil {
		h.logger.Error("Unauthorized user", "fn", fn, "err", err)
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	query := `UPDATE cart_items
						SET quantity = quantity + 1
						WHERE user_id = ? AND product_id = ?`

	res, err := h.storage.DB.Exec(query, userID, productID)
	if err != nil {
		h.logger.Error("Failed to increase cart item", "fn", fn, "user_id", userID, "product_id", productID, "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	rows, err := res.RowsAffected()
	if err != nil {
		h.logger.Error("Failed to get rows affected", "fn", fn, "err", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if rows == 0 {
		h.logger.Warn("Cart item not found", "fn", fn, "user_id", userID, "product_id", productID)
		http.Error(w, "item not in cart", http.StatusNotFound)
		return
	}

	h.logger.Info("IncreaseCartItemHandler executed successfully", "fn", fn, "user_id", userID, "product_id", productID)
	redirectBack(w, r)
}


func (h *Handler) DecreaseCartItemHandler(w http.ResponseWriter, r *http.Request) {
	const fn = "internal.handlers.DecreaseCart"

	if err := r.ParseForm(); err != nil {
		h.logger.Error("Failed to parse form", "fn", fn, "err", err)
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	productID, err := getProductID(r)
	if err != nil {
		h.logger.Error("Invalid product_id", "fn", fn, "err", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	userID, err := getUserID(r)
	if err != nil {
		h.logger.Error("Unauthorized user", "fn", fn, "err", err)
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	query := `SELECT quantity
						FROM cart_items
						WHERE user_id = ? AND product_id = ?`

	var quantity int
	err = h.storage.DB.QueryRow(query, userID, productID).Scan(&quantity)

	if err != nil {
		h.logger.Warn("Cart item not found", "fn", fn, "user_id", userID, "product_id", productID, "err", err)
		http.Error(w, "item not found", http.StatusNotFound)
		return
	}

	if quantity == 1 {
		query := `DELETE FROM cart_items
							WHERE user_id = ? AND product_id = ?`
		_, err = h.storage.DB.Exec(query, userID, productID)

		if err != nil {
			h.logger.Error("Failed to delete cart item", "fn", fn, "user_id", userID, "product_id", productID, "err", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	} else {
		query := `UPDATE cart_items
							SET quantity = quantity - 1
							WHERE user_id = ? AND product_id = ?`

		_, err = h.storage.DB.Exec(query, userID, productID)

		if err != nil {
			h.logger.Error("Failed to decrease cart item", "fn", fn, "user_id", userID, "product_id", productID, "err", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	h.logger.Info("DecreaseCartItemHandler executed successfully", "fn", fn, "user_id", userID, "product_id", productID)
	redirectBack(w, r)
}

func getProductID(r *http.Request) (int, error) {
  productIDStr := r.FormValue("product_id")
  if productIDStr == "" {
    return 0, errors.New("Field 'product_id' is required")
  }

  productID, err := strconv.Atoi(productIDStr)
  if err != nil {
    return 0, err
  }

	return productID, nil
}

func redirectBack(w http.ResponseWriter, r *http.Request) {
    referer := r.Header.Get("Referer")
    if referer == "" {
        referer = "/"
    }
    http.Redirect(w, r, referer, http.StatusSeeOther)
}