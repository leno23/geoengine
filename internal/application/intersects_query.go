package application

type BoundingBox struct {
	MinLat, MinLon, MaxLat, MaxLon float64
}

func (bb *BoundingBox) Intersects(other BoundingBox) bool {
	return bb.MinLat <= other.MaxLat && bb.MaxLat >= other.MinLat &&
		bb.MinLon <= other.MaxLon && bb.MaxLon >= other.MinLon
}

func (bb *BoundingBox) Contains(lat, lon float64) bool {
	return lat >= bb.MinLat && lat <= bb.MaxLat &&
		lon >= bb.MinLon && lon <= bb.MaxLon
}

func (bb *BoundingBox) Expand(factor float64) BoundingBox {
	dLat := (bb.MaxLat - bb.MinLat) * factor / 2
	dLon := (bb.MaxLon - bb.MinLon) * factor / 2
	return BoundingBox{
		MinLat: bb.MinLat - dLat,
		MinLon: bb.MinLon - dLon,
		MaxLat: bb.MaxLat + dLat,
		MaxLon: bb.MaxLon + dLon,
	}
}
