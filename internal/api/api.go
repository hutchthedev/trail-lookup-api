// Package api wires HTTP routes to the spatial store and handles request
// parsing, validation, and JSON/GeoJSON responses.
package api

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/brandonhutchinson/trail-lookup-api/internal/geo"
	"github.com/brandonhutchinson/trail-lookup-api/internal/store"
)

// Store is the set of spatial queries the API needs. Defining the interface
// here (rather than importing a concrete type) lets tests supply a fake.
type Store interface {
	TrailsNear(ctx context.Context, lat, lng, radiusM float64) ([]store.Trail, error)
	LandAt(ctx context.Context, lat, lng float64) ([]store.LandUnit, error)
	TrailsInBBox(ctx context.Context, b geo.BBox) ([]store.Trail, error)
}

// NewRouter returns an http.Handler with all routes registered.
func NewRouter(s Store, logger *slog.Logger) http.Handler {
	h := &handler{store: s, logger: logger}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.healthz)
	mux.HandleFunc("GET /trails/near", h.trailsNear)
	mux.HandleFunc("GET /land", h.landAt)
	mux.HandleFunc("GET /export", h.export)
	return mux
}

type handler struct {
	store  Store
	logger *slog.Logger
}

func (h *handler) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

const defaultRadiusM = 5000

// trailsNear: GET /trails/near?lat=&lng=&radius_m=
func (h *handler) trailsNear(w http.ResponseWriter, r *http.Request) {
	lat, lng, ok := h.latLng(w, r)
	if !ok {
		return
	}

	radiusM := float64(defaultRadiusM)
	if raw := r.URL.Query().Get("radius_m"); raw != "" {
		v, err := strconv.ParseFloat(raw, 64)
		if err != nil || v <= 0 {
			h.badRequest(w, "radius_m must be a positive number")
			return
		}
		radiusM = v
	}

	trails, err := h.store.TrailsNear(r.Context(), lat, lng, radiusM)
	if err != nil {
		h.internal(w, "query trails near", err)
		return
	}

	fc := geo.NewFeatureCollection()
	for _, t := range trails {
		props := map[string]any{"id": t.ID, "name": t.Name}
		if t.DistanceM != nil {
			props["distance_m"] = *t.DistanceM
		}
		fc.Add(t.GeoJSON, props)
	}
	writeJSON(w, http.StatusOK, fc)
}

// landAt: GET /land?lat=&lng=
func (h *handler) landAt(w http.ResponseWriter, r *http.Request) {
	lat, lng, ok := h.latLng(w, r)
	if !ok {
		return
	}

	units, err := h.store.LandAt(r.Context(), lat, lng)
	if err != nil {
		h.internal(w, "query land at", err)
		return
	}

	fc := geo.NewFeatureCollection()
	for _, u := range units {
		fc.Add(u.GeoJSON, map[string]any{"id": u.ID, "name": u.Name, "agency": u.Agency})
	}
	writeJSON(w, http.StatusOK, fc)
}

// export: GET /export?bbox=minLng,minLat,maxLng,maxLat  (an "offline pack")
func (h *handler) export(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("bbox")
	if raw == "" {
		h.badRequest(w, "bbox query parameter is required (minLng,minLat,maxLng,maxLat)")
		return
	}
	b, err := geo.ParseBBox(raw)
	if err != nil {
		h.badRequest(w, err.Error())
		return
	}

	trails, err := h.store.TrailsInBBox(r.Context(), b)
	if err != nil {
		h.internal(w, "query trails in bbox", err)
		return
	}

	fc := geo.NewFeatureCollection()
	for _, t := range trails {
		fc.Add(t.GeoJSON, map[string]any{"id": t.ID, "name": t.Name})
	}
	writeJSON(w, http.StatusOK, fc)
}

// latLng parses and validates the shared lat/lng query parameters, writing the
// appropriate 400 response itself if they're missing or invalid.
func (h *handler) latLng(w http.ResponseWriter, r *http.Request) (lat, lng float64, ok bool) {
	q := r.URL.Query()
	lat, err := strconv.ParseFloat(q.Get("lat"), 64)
	if err != nil {
		h.badRequest(w, "lat must be a number")
		return 0, 0, false
	}
	lng, err = strconv.ParseFloat(q.Get("lng"), 64)
	if err != nil {
		h.badRequest(w, "lng must be a number")
		return 0, 0, false
	}
	if err := geo.ValidateLngLat(lng, lat); err != nil {
		h.badRequest(w, err.Error())
		return 0, 0, false
	}
	return lat, lng, true
}

func (h *handler) badRequest(w http.ResponseWriter, msg string) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": msg})
}

func (h *handler) internal(w http.ResponseWriter, op string, err error) {
	// Log the real error; return a generic message so internals don't leak.
	h.logger.Error("request failed", "op", op, "err", err)
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
