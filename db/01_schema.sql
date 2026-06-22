-- Enable PostGIS and define the spatial tables.
-- The GiST indexes are what make ST_DWithin / && lookups fast.
CREATE EXTENSION IF NOT EXISTS postgis;

CREATE TABLE IF NOT EXISTS trails (
    id   BIGSERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    geom geometry(LineString, 4326) NOT NULL
);
CREATE INDEX IF NOT EXISTS trails_geom_gist ON trails USING GIST (geom);

CREATE TABLE IF NOT EXISTS land_units (
    id     BIGSERIAL PRIMARY KEY,
    name   TEXT NOT NULL,
    agency TEXT NOT NULL,
    geom   geometry(Polygon, 4326) NOT NULL
);
CREATE INDEX IF NOT EXISTS land_units_geom_gist ON land_units USING GIST (geom);
