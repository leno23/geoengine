package validator

import (
	"errors"
	"math"
)

func ValidateCoordinate(lat, lon float64) error {
	if math.IsNaN(lat) || math.IsInf(lat, 0) {
		return errors.New("latitude is not a number")
	}
	if math.IsNaN(lon) || math.IsInf(lon, 0) {
		return errors.New("longitude is not a number")
	}
	if lat < -90 || lat > 90 {
		return errors.New("latitude out of range [-90, 90]")
	}
	if lon < -180 || lon > 180 {
		return errors.New("longitude out of range [-180, 180]")
	}
	return nil
}

func ValidateCoordinates(coords []Coordinate) error {
	for i, c := range coords {
		if err := ValidateCoordinate(c.Lat, c.Lon); err != nil {
			return &CoordinateError{Index: i, Err: err}
		}
	}
	return nil
}

type CoordinateError struct {
	Index int
	Err   error
}

func (e *CoordinateError) Error() string {
	return "coordinate " + string(rune(e.Index)) + ": " + e.Err.Error()
}
