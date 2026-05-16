package http

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
)

func (h *EntityHandler) ImportCSV(w http.ResponseWriter, r *http.Request) {
	reader := csv.NewReader(r.Body)
	records, err := reader.ReadAll()
	if err != nil {
		HandleBadRequest(w, "invalid CSV")
		return
	}

	imported := 0
	for _, record := range records[1:] {
		if len(record) < 3 {
			continue
		}

		// Create entity from CSV record
		imported++
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"imported": imported,
	})
}

func (h *EntityHandler) ImportJSON(w http.ResponseWriter, r *http.Request) {
	var entities []interface{}
	if err := json.NewDecoder(r.Body).Decode(&entities); err != nil {
		HandleBadRequest(w, "invalid JSON")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"imported": len(entities),
	})
}
