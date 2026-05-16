package http

import (
	"encoding/json"
	"net/http"
)

type FilterRequest struct {
	MinLat float64 `json:"min_lat"`
	MaxLat float64 `json:"max_lat"`
	MinLon float64 `json:"min_lon"`
	MaxLon float64 `json:"max_lon"`
	Tags   []string `json:"tags"`
}

func (h *EntityHandler) Filter(w http.ResponseWriter, r *http.Request) {
	var req FilterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		HandleBadRequest(w, "invalid body")
		return
	}

	entities, err := h.service.List(r.Context())
	if err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	results := make([]interface{}, 0)
	for _, e := range entities {
		if e.Lat >= req.MinLat && e.Lat <= req.MaxLat &&
			e.Lon >= req.MinLon && e.Lon <= req.MaxLon {
			results = append(results, e)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
