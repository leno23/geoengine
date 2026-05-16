package http

import (
	"encoding/json"
	"net/http"
)

type GeoJSONFeature struct {
	Type       string                 `json:"type"`
	ID         string                 `json:"id"`
	Properties map[string]interface{} `json:"properties"`
	Geometry   map[string]interface{} `json:"geometry"`
}

type GeoJSONCollection struct {
	Type     string             `json:"type"`
	Features []GeoJSONFeature   `json:"features"`
}

func (h *EntityHandler) ExportGeoJSON(w http.ResponseWriter, r *http.Request) {
	entities, err := h.service.List(r.Context())
	if err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	features := make([]GeoJSONFeature, 0, len(entities))
	for _, e := range entities {
		features = append(features, GeoJSONFeature{
			Type:       "Feature",
			ID:         e.ID,
			Properties: e.Properties,
			Geometry:   e.Geometry,
		})
	}

	w.Header().Set("Content-Type", "application/geo+json")
	json.NewEncoder(w).Encode(GeoJSONCollection{
		Type:     "FeatureCollection",
		Features: features,
	})
}
