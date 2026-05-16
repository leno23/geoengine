package http

import (
	"encoding/csv"
	"net/http"
)

func (h *EntityHandler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	entities, err := h.service.List(r.Context())
	if err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=entities.csv")

	writer := csv.NewWriter(w)
	writer.Write([]string{"id", "name", "lat", "lon", "description"})

	for _, e := range entities {
		writer.Write([]string{
			e.ID,
			e.Name,
			fmt.Sprintf("%.6f", e.Lat),
			fmt.Sprintf("%.6f", e.Lon),
			e.Description,
		})
	}

	writer.Flush()
}
