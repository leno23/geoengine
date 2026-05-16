package http

import (
	"encoding/xml"
	"net/http"
)

type KML struct {
	XMLName     xml.Name `xml:"kml"`
	XMLNS       string   `xml:"xmlns,attr"`
	Document    Document `xml:"Document"`
}

type Document struct {
	Placemarks []Placemark `xml:"Placemark"`
}

type Placemark struct {
	Name        string `xml:"name"`
	Description string `xml:"description"`
	Point       Point  `xml:"Point"`
}

type Point struct {
	Coordinates string `xml:"coordinates"`
}

func (h *EntityHandler) ExportKML(w http.ResponseWriter, r *http.Request) {
	entities, err := h.service.List(r.Context())
	if err != nil {
		HandleError(w, err, http.StatusInternalServerError)
		return
	}

	placemarks := make([]Placemark, 0, len(entities))
	for _, e := range entities {
		placemarks = append(placemarks, Placemark{
			Name:        e.ID,
			Description: e.Description,
			Point:       Point{Coordinates: e.Coordinates},
		})
	}

	w.Header().Set("Content-Type", "application/vnd.google-earth.kml+xml")
	xml.NewEncoder(w).Encode(KML{
		XMLNS: "http://www.opengis.net/kml/2.2",
		Document: Document{Placemarks: placemarks},
	})
}
