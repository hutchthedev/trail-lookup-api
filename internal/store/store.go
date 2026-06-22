// Package store contains the PostGIS-backed queries for trails and land units.
// Geometry columns are serialized to GeoJSON inside the database (ST_AsGeoJSON)
// so the rest of the app never has to understand WKB.
package store

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/brandonhutchinson/trail-lookup-api/internal/geo"
)

// Trail is a trail row with its geometry already serialized to GeoJSON.
type Trail struct {
	ID        int64
	Name      string
	GeoJSON   json.RawMessage
	DistanceM *float64 // populated by proximity queries; nil otherwise
}

// LandUnit is a land-management polygon (e.g., a USFS or BLM unit).
type LandUnit struct {
	ID      int64
	Name    string
	Agency  string
	GeoJSON json.RawMessage
}

// Store runs spatial queries against PostGIS.
type Store struct {
	pool *pgxpool.Pool
}

// New returns a Store backed by the given connection pool.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// TrailsNear returns trails within radiusM meters of (lat,lng), nearest first.
// Casting to ::geography makes ST_DWithin/ST_Distance operate in meters on the
// spheroid rather than in raw degrees.
func (s *Store) TrailsNear(ctx context.Context, lat, lng, radiusM float64) ([]Trail, error) {
	const q = `
		SELECT id, name,
		       ST_AsGeoJSON(geom)::json AS geojson,
		       ST_Distance(geom::geography, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography) AS dist_m
		FROM trails
		WHERE ST_DWithin(geom::geography, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography, $3)
		ORDER BY dist_m
		LIMIT 100`

	rows, err := s.pool.Query(ctx, q, lng, lat, radiusM) // ST_MakePoint takes (x=lng, y=lat)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Trail
	for rows.Next() {
		var t Trail
		var dist float64
		if err := rows.Scan(&t.ID, &t.Name, &t.GeoJSON, &dist); err != nil {
			return nil, err
		}
		t.DistanceM = &dist
		out = append(out, t)
	}
	return out, rows.Err()
}

// LandAt returns the land unit(s) whose polygon contains (lat,lng).
func (s *Store) LandAt(ctx context.Context, lat, lng float64) ([]LandUnit, error) {
	const q = `
		SELECT id, name, agency, ST_AsGeoJSON(geom)::json AS geojson
		FROM land_units
		WHERE ST_Contains(geom, ST_SetSRID(ST_MakePoint($1, $2), 4326))`

	rows, err := s.pool.Query(ctx, q, lng, lat)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []LandUnit
	for rows.Next() {
		var u LandUnit
		if err := rows.Scan(&u.ID, &u.Name, &u.Agency, &u.GeoJSON); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// TrailsInBBox returns every trail intersecting the bounding box. The && operator
// is index-accelerated by the GiST index, which is what makes an "offline pack"
// export fast even over large tables.
func (s *Store) TrailsInBBox(ctx context.Context, b geo.BBox) ([]Trail, error) {
	const q = `
		SELECT id, name, ST_AsGeoJSON(geom)::json AS geojson
		FROM trails
		WHERE geom && ST_MakeEnvelope($1, $2, $3, $4, 4326)`

	rows, err := s.pool.Query(ctx, q, b.MinLng, b.MinLat, b.MaxLng, b.MaxLat)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Trail
	for rows.Next() {
		var t Trail
		if err := rows.Scan(&t.ID, &t.Name, &t.GeoJSON); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
