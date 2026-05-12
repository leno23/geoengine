package memory

import (
"math"
"sort"
"sync"

"github.com/tidwall/geoengine/internal/domain"
)

// Index provides a simple in-memory index implementation.
type Index struct {
mu      sync.RWMutex
entries map[string]indexEntry
}

type indexEntry struct {
coord    domain.Coordinate
altitude float64
}

// NewIndex constructs a new in-memory index.
func NewIndex() *Index {
return &Index{entries: make(map[string]indexEntry)}
}

// Insert upserts a spatial entity into the index.
func (i *Index) Insert(entity *domain.SpatialEntity) error {
if entity == nil {
return nil
}
entry := indexEntry{
coord: domain.Coordinate{Latitude: entity.Latitude, Longitude: entity.Longitude},
altitude: entity.Altitude,
}
i.mu.Lock()
i.entries[entity.ID] = entry
i.mu.Unlock()
return nil
}

// Remove deletes an entity from the index.
func (i *Index) Remove(id string) error {
i.mu.Lock()
delete(i.entries, id)
i.mu.Unlock()
return nil
}

// Search executes a spatial query against the index.
func (i *Index) Search(query domain.IndexQuery) ([]domain.IndexMatch, error) {
i.mu.RLock()
defer i.mu.RUnlock()

matches := make([]domain.IndexMatch, 0, len(i.entries))

	switch query.Mode {
	case domain.IndexModeBoundingBox:
		matches = append(matches, i.searchBoundingBox(query)...)
	case domain.IndexModePolygon:
		matches = append(matches, i.searchPolygon(query)...)
	case domain.IndexModeNearest:
		matches = append(matches, i.searchNearest(query)...)
	default:
		matches = append(matches, i.searchRadius(query)...)
	}

if query.Limit > 0 && len(matches) > query.Limit {
matches = matches[:query.Limit]
}
return matches, nil
}

// Stats returns basic index statistics.
func (i *Index) Stats() domain.IndexStats {
i.mu.RLock()
defer i.mu.RUnlock()

count := int64(len(i.entries))
return domain.IndexStats{
EntityCount: count,
MemoryBytes: count * 64,
Depth:       1,
}
}

func (i *Index) searchRadius(query domain.IndexQuery) []domain.IndexMatch {
matches := make([]domain.IndexMatch, 0, len(i.entries))
for id, entry := range i.entries {
distance := distanceKM(query, entry)
if query.RadiusKM <= 0 || distance <= query.RadiusKM {
matches = append(matches, domain.IndexMatch{ID: id, DistanceKM: distance})
}
}

sort.Slice(matches, func(i, j int) bool { return matches[i].DistanceKM < matches[j].DistanceKM })
return matches
}

func (i *Index) searchNearest(query domain.IndexQuery) []domain.IndexMatch {
matches := make([]domain.IndexMatch, 0, len(i.entries))
for id, entry := range i.entries {
distance := distanceKM(query, entry)
matches = append(matches, domain.IndexMatch{ID: id, DistanceKM: distance})
}

sort.Slice(matches, func(i, j int) bool { return matches[i].DistanceKM < matches[j].DistanceKM })
return matches
}

func (i *Index) searchBoundingBox(query domain.IndexQuery) []domain.IndexMatch {
if query.BoundingBox == nil {
return nil
}
box := query.BoundingBox
matches := make([]domain.IndexMatch, 0, len(i.entries))
for id, entry := range i.entries {
if entry.coord.Latitude < box.Min.Latitude || entry.coord.Latitude > box.Max.Latitude {
continue
}
if entry.coord.Longitude < box.Min.Longitude || entry.coord.Longitude > box.Max.Longitude {
continue
}
matches = append(matches, domain.IndexMatch{ID: id})
}
return matches
}

func (i *Index) searchPolygon(query domain.IndexQuery) []domain.IndexMatch {
if len(query.Polygon) == 0 {
return nil
}
matches := make([]domain.IndexMatch, 0, len(i.entries))
for id, entry := range i.entries {
if pointInPolygon(entry.coord, query.Polygon) {
matches = append(matches, domain.IndexMatch{ID: id})
}
}
return matches
}

func distanceKM(query domain.IndexQuery, entry indexEntry) float64 {
horizontal := haversineKM(query.Center, entry.coord)
if !query.Use3D || query.AltitudeMeters == nil {
return horizontal
}
altitudeDeltaKM := math.Abs(entry.altitude-*query.AltitudeMeters) / 1000.0
return math.Sqrt(horizontal*horizontal + altitudeDeltaKM*altitudeDeltaKM)
}

func haversineKM(a, b domain.Coordinate) float64 {
const radius = 6371.0088
lat1 := degreesToRadians(a.Latitude)
lat2 := degreesToRadians(b.Latitude)
dLat := lat2 - lat1
dLon := degreesToRadians(b.Longitude - a.Longitude)

sinLat := math.Sin(dLat / 2)
sinLon := math.Sin(dLon / 2)

aVal := sinLat*sinLat + math.Cos(lat1)*math.Cos(lat2)*sinLon*sinLon
cVal := 2 * math.Atan2(math.Sqrt(aVal), math.Sqrt(1-aVal))
return radius * cVal
}

func degreesToRadians(deg float64) float64 {
return deg * math.Pi / 180
}

func pointInPolygon(point domain.Coordinate, polygon []domain.Coordinate) bool {
	inside := false
	j := len(polygon) - 1
	for i := 0; i < len(polygon); i++ {
		iCoord := polygon[i]
		jCoord := polygon[j]
		intersect := (iCoord.Latitude > point.Latitude) != (jCoord.Latitude > point.Latitude) &&
			point.Longitude < (jCoord.Longitude-iCoord.Longitude)*(point.Latitude-iCoord.Latitude)/(jCoord.Latitude-iCoord.Latitude)+iCoord.Longitude
		if intersect {
			inside = !inside
		}
j = i
}
return inside
}
