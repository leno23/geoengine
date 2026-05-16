package index

import (
	"math"
	"sort"
)

type SpatialIndex struct {
	entries []Entry
}

type Entry struct {
	ID  string
	Lat float64
	Lon float64
}

func NewSpatialIndex() *SpatialIndex {
	return &SpatialIndex{entries: make([]Entry, 0)}
}

func (si *SpatialIndex) Insert(id string, lat, lon float64) {
	si.entries = append(si.entries, Entry{ID: id, Lat: lat, Lon: lon})
}

func (si *SpatialIndex) Query(lat, lon, radius float64, limit int) []Entry {
	type scored struct {
		entry Entry
		dist  float64
	}

	var scoredEntries []scored
	for _, e := range si.entries {
		d := haversine(lat, lon, e.Lat, e.Lon)
		if d <= radius {
			scoredEntries = append(scoredEntries, scored{entry: e, dist: d})
		}
	}

	sort.Slice(scoredEntries, func(i, j int) bool {
		return scoredEntries[i].dist < scoredEntries[j].dist
	})

	if limit > 0 && len(scoredEntries) > limit {
		scoredEntries = scoredEntries[:limit]
	}

	results := make([]Entry, len(scoredEntries))
	for i, s := range scoredEntries {
		results[i] = s.entry
	}
	return results
}

func haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	return R * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}
