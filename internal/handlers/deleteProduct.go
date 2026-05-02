package handlers

import "net/http"

func (h *Handler) DeleteProductHandler(w http.ResponseWriter, r *http.Request) {
	const fn = "internal.handlers.Delete"

	query := "DELETE FROM products WHERE id = ?"
	id := r.PathValue("id")

	res, err := h.storage.DB.Exec(query, id)
	if err != nil {
		h.logger.Error("Query error", "fn", fn, "query", query, "product_id", id, "err", err)
		http.Error(w, "Delete query error: " + err.Error(), http.StatusInternalServerError)
		return
	}

	rows, err := res.RowsAffected()
	if err != nil {
		h.logger.Error("RowsAffected error", "fn", fn, "product_id", id, "err", err)
		http.Error(w, "RowsAffected error: " + err.Error(), http.StatusInternalServerError)
		return
	}

	if rows == 0 {
		h.logger.Error("Product not found", "fn", fn, "product_id", id)
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	h.logger.Info("product deleted successfully", "fn", fn, "product_id", id)
	
	http.Redirect(w, r, "/", http.StatusSeeOther)
	h.logger.Info("Redirect success", "fn", fn)
}