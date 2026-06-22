# trail-lookup-api

A small Go + PostGIS service for trail navigation and land-use intelligence:
given a location, it returns nearby trails and the land-management unit you're
standing in, and it can export a bounding box of trails as GeoJSON for offline
use.

Built as a focused learning project mapping to the kind of geospatial backend
work an off-road mapping team does (Go, PostGIS, GeoJSON, offline packs).

## Endpoints

| Method & path | Purpose |
|---|---|
| `GET /healthz` | Liveness check |
| `GET /trails/near?lat=&lng=&radius_m=` | Trails within `radius_m` (default 5000 m), nearest first |
| `GET /land?lat=&lng=` | Land-management unit(s) containing the point |
| `GET /export?bbox=minLng,minLat,maxLng,maxLat` | All trails in the box, as a GeoJSON "offline pack" |

Every response is a GeoJSON `FeatureCollection`, so the output drops straight
into a map client.

## Run it

```bash
go mod tidy          # resolve dependencies (writes go.sum) -- run once
docker compose up --build
```

The `db` service auto-loads `db/01_schema.sql` then `db/02_seed.sql` on first
boot (sample trails and land units around Kalispell, MT).

### Try it

```bash
curl 'http://localhost:8080/healthz'

# Trails within 8 km of a point near Kalispell
curl 'http://localhost:8080/trails/near?lat=48.19&lng=-114.33&radius_m=8000'

# Which land unit contains this point?
curl 'http://localhost:8080/land?lat=48.20&lng=-114.30'

# Offline pack: every trail in a bounding box
curl 'http://localhost:8080/export?bbox=-114.45,48.10,-114.20,48.45'
```

## Test

```bash
go test ./...
```

`internal/geo` has pure unit tests (no DB); `internal/api` tests the HTTP layer
against a fake store, so the whole suite runs without Postgres.

## Layout

```
main.go                 server wiring, config, graceful shutdown
internal/geo/           GeoJSON types + bbox/coord parsing (DB-free, unit-tested)
internal/store/         PostGIS queries (pgx)
internal/api/           HTTP routing, request validation, JSON responses
db/                     schema + seed (auto-run by the postgis container)
```

## Where to take it next

- **Vector tiles:** add `GET /tiles/{z}/{x}/{y}.mvt` backed by PostGIS
  `ST_AsMVT`. Map clients render these natively, and it's the highest-signal
  feature to add.
- **Real data:** load trails from OpenStreetMap (Overpass) and public-land
  boundaries from BLM/USFS instead of the seed rows.
- **Sync:** a `?since=<timestamp>` parameter so a mobile client can pull only
  what changed (the "sync-heavy" pattern offline maps rely on).
