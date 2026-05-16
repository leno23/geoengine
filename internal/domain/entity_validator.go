package domain

import (
	"errors"
	"fmt"
	"strings"
)

type EntityValidator struct {
	rules []ValidationRule
}

type ValidationRule interface {
	Validate(entity *SpatialEntity) error
}

type RequiredFieldRule struct {
	Fields []string
}

func (r *RequiredFieldRule) Validate(entity *SpatialEntity) error {
	for _, field := range r.Fields {
		switch field {
		case "id":
			if entity.ID == "" {
				return errors.New("id is required")
			}
		case "name":
			if entity.Name == "" {
				return errors.New("name is required")
			}
		case "coordinates":
			if len(entity.Coordinates) == 0 {
				return errors.New("coordinates are required")
			}
		}
	}
	return nil
}

type CoordinateRangeRule struct {
	MinLat, MaxLat float64
	MinLon, MaxLon float64
}

func (r *CoordinateRangeRule) Validate(entity *SpatialEntity) error {
	for _, coord := range entity.Coordinates {
		if coord.Lat < r.MinLat || coord.Lat > r.MaxLat {
			return fmt.Errorf("latitude %.6f out of range [%.1f, %.1f]", coord.Lat, r.MinLat, r.MaxLat)
		}
		if coord.Lon < r.MinLon || coord.Lon > r.MaxLon {
			return fmt.Errorf("longitude %.6f out of range [%.1f, %.1f]", coord.Lon, r.MinLon, r.MaxLon)
		}
	}
	return nil
}

func NewEntityValidator() *EntityValidator {
	return &EntityValidator{
		rules: []ValidationRule{
			&RequiredFieldRule{Fields: []string{"id", "name", "coordinates"}},
			&CoordinateRangeRule{MinLat: -90, MaxLat: 90, MinLon: -180, MaxLon: 180},
		},
	}
}

func (ev *EntityValidator) Validate(entity *SpatialEntity) error {
	var errs []string
	for _, rule := range ev.rules {
		if err := rule.Validate(entity); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}
