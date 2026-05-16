package http

import (
	"encoding/json"
	"net/http"
)

type DatasetStats struct {
	Name        string `json:"name"`
	EntityCount int64  `json:"entity_count"`
}

func (h *EntityHandler) DatasetStats(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	count, err := h.service.CountByDataset(r.Context(), name)
	if err != nil {
		HandleInternalError(w, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(DatasetStats{Name: name, EntityCount: count})
}
