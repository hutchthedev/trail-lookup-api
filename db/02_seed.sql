-- Sample data near Kalispell / the Flathead Valley, Montana.
-- Coordinates are WGS84 in (longitude latitude) order, as PostGIS expects.

INSERT INTO trails (name, geom) VALUES
    ('Lone Pine Ridge',      ST_GeomFromText('LINESTRING(-114.34 48.18, -114.33 48.19, -114.32 48.20)', 4326)),
    ('Foys Lake Loop',       ST_GeomFromText('LINESTRING(-114.36 48.18, -114.35 48.17)', 4326)),
    ('Whitefish Trail Spur', ST_GeomFromText('LINESTRING(-114.40 48.39, -114.39 48.40, -114.38 48.40)', 4326));

INSERT INTO land_units (name, agency, geom) VALUES
    ('Flathead National Forest (sample block)', 'USFS',
     ST_GeomFromText('POLYGON((-114.40 48.10, -114.20 48.10, -114.20 48.30, -114.40 48.30, -114.40 48.10))', 4326)),
    ('BLM Sample Parcel', 'BLM',
     ST_GeomFromText('POLYGON((-114.45 48.35, -114.36 48.35, -114.36 48.42, -114.45 48.42, -114.45 48.35))', 4326));
