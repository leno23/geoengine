package http

import (
	"encoding/json"
	"net/http"
	"sort"
)

type SortRequest struct {
	Field string `json:"field"`
	Order string `json:"order"`
}

func (h *EntityHandler) Sort(w http.ResponseWriter, r *http.Request) {
	entities, err := h.service.List(r.Context())
	if err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	field := r.URL.Query().Get("field")
	order := r.URL.Query().Get("order")
	if order == "" {
		order = "asc"
	}

	sort.Slice(entities, func(i, j int) bool {
		if order == "desc" {
			return entities[i].Name > entities[j].Name
		}
		return entities[i].Name < entities[j].Name
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entities)
}
