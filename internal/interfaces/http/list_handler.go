package http

import (
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *EntityHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	entities, total, err := h.service.ListPaginated(r.Context(), page, pageSize)
	if err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"entities": entities,
		"total":    total,
		"page":     page,
		"page_size": pageSize,
	})
}
