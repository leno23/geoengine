package http

import (
	"encoding/json"
	"net/http"
)

func (h *EntityHandler) Patch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	entity, err := h.service.Retrieve(r.Context(), id)
	if err != nil {
		HandleNotFound(w, "entity")
		return
	}

	var updates map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		HandleBadRequest(w, "invalid request body")
		return
	}

	for key, value := range updates {
		switch key {
		case "latitude":
			if v, ok := value.(float64); ok {
				entity.Latitude = v
			}
		case "longitude":
			if v, ok := value.(float64); ok {
				entity.Longitude = v
			}
		case "metadata":
			if v, ok := value.(map[string]interface{}); ok {
				entity.Metadata = v
			}
		}
	}

	if err := h.service.Update(r.Context(), entity); err != nil {
		HandleInternalError(w, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entity)
}
