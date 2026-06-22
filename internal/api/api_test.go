package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/brandonhutchinson/trail-lookup-api/internal/geo"
	"github.com/brandonhutchinson/trail-lookup-api/internal/store"
)

// fakeStore implements Store with canned data, so handler tests run without a
// database. This is the payoff of defining the Store interface in this package.
type fakeStore struct {
	trails []store.Trail
	units  []store.LandUnit
}

func (f fakeStore) TrailsNear(context.Context, float64, float64, float64) ([]store.Trail, error) {
	return f.trails, nil
}
func (f fakeStore) LandAt(context.Context, float64, float64) ([]store.LandUnit, error) {
	return f.units, nil
}
func (f fakeStore) TrailsInBBox(context.Context, geo.BBox) ([]store.Trail, error) {
	return f.trails, nil
}

func testLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestTrailsNear(t *testing.T) {
	dist := 123.4
	fs := fakeStore{trails: []store.Trail{{
		ID:        1,
		Name:      "Lone Pine Ridge",
		GeoJSON:   json.RawMessage(`{"type":"LineString","coordinates":[[-114.34,48.18],[-114.32,48.20]]}`),
		DistanceM: &dist,
	}}}
	srv := NewRouter(fs, testLogger())

	tests := []struct {
		name       string
		target     string
		wantStatus int
	}{
		{"valid", "/trails/near?lat=48.19&lng=-114.33", http.StatusOK},
		{"missing lng", "/trails/near?lat=48.19", http.StatusBadRequest},
		{"bad lat", "/trails/near?lat=abc&lng=-114.33", http.StatusBadRequest},
		{"lat out of range", "/trails/near?lat=120&lng=-114.33", http.StatusBadRequest},
		{"negative radius", "/trails/near?lat=48.19&lng=-114.33&radius_m=-5", http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tt.target, nil)
			srv.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantStatus == http.StatusOK {
				var fc geo.FeatureCollection
				if err := json.Unmarshal(rec.Body.Bytes(), &fc); err != nil {
					t.Fatalf("response is not valid GeoJSON: %v", err)
				}
				if fc.Type != "FeatureCollection" || len(fc.Features) != 1 {
					t.Fatalf("unexpected collection: %+v", fc)
				}
			}
		})
	}
}

func TestExportRequiresBBox(t *testing.T) {
	srv := NewRouter(fakeStore{}, testLogger())

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/export", nil))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
