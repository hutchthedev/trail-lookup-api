// Package geo holds GeoJSON helpers and geometry value types that are
// independent of the database, so they can be unit-tested in isolation.
package geo

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Feature is a single GeoJSON feature. Geometry is kept as raw JSON because
// PostGIS already hands us valid GeoJSON via ST_AsGeoJSON; re-parsing it would
// be wasted work.
type Feature struct {
	Type       string          `json:"type"`
	Geometry   json.RawMessage `json:"geometry"`
	Properties map[string]any  `json:"properties"`
}

// FeatureCollection is a GeoJSON FeatureCollection, the shape every endpoint
// returns so clients (and mobile map SDKs) get a single consistent format.
type FeatureCollection struct {
	Type     string    `json:"type"`
	Features []Feature `json:"features"`
}

// NewFeatureCollection returns an empty, JSON-ready collection.
func NewFeatureCollection() FeatureCollection {
	return FeatureCollection{Type: "FeatureCollection", Features: []Feature{}}
}

// Add appends a feature built from raw GeoJSON geometry and properties.
func (fc *FeatureCollection) Add(geometry json.RawMessage, props map[string]any) {
	fc.Features = append(fc.Features, Feature{
		Type:       "Feature",
		Geometry:   geometry,
		Properties: props,
	})
}

// BBox is a geographic bounding box in WGS84 (EPSG:4326) degrees.
type BBox struct {
	MinLng, MinLat, MaxLng, MaxLat float64
}

// ParseBBox parses "minLng,minLat,maxLng,maxLat" and validates ranges/order.
func ParseBBox(s string) (BBox, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 4 {
		return BBox{}, fmt.Errorf("bbox must have 4 comma-separated values, got %d", len(parts))
	}

	vals := make([]float64, 4)
	for i, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return BBox{}, fmt.Errorf("bbox value %q is not a number", p)
		}
		vals[i] = v
	}

	b := BBox{MinLng: vals[0], MinLat: vals[1], MaxLng: vals[2], MaxLat: vals[3]}
	if err := ValidateLngLat(b.MinLng, b.MinLat); err != nil {
		return BBox{}, err
	}
	if err := ValidateLngLat(b.MaxLng, b.MaxLat); err != nil {
		return BBox{}, err
	}
	if b.MinLng >= b.MaxLng || b.MinLat >= b.MaxLat {
		return BBox{}, fmt.Errorf("bbox min must be less than max")
	}
	return b, nil
}

// ValidateLngLat checks that a coordinate falls within valid WGS84 ranges.
func ValidateLngLat(lng, lat float64) error {
	if lng < -180 || lng > 180 {
		return fmt.Errorf("longitude %g out of range [-180,180]", lng)
	}
	if lat < -90 || lat > 90 {
		return fmt.Errorf("latitude %g out of range [-90,90]", lat)
	}
	return nil
}
