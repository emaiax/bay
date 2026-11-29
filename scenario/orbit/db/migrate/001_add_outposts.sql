CREATE TABLE outposts (id integer PRIMARY KEY, world_id integer NOT NULL REFERENCES worlds (id), name text NOT NULL);
-- The outposts of each world, from home outwards.
INSERT INTO outposts VALUES
  (1, 1, 'lua base'),
  (2, 1, 'lagrange station'),
  (3, 2, 'proxima landing'),
  (4, 2, 'terminator ridge'),
  (5, 3, 'inner relay'),
  (6, 4, 'barnard ice works'),
  (7, 5, 'cc highlands'),
  (8, 5, 'cc tidal camp'),
  (9, 6, 'd dayside dome'),
  (10, 7, 'e harbor'),
  (11, 7, 'e twilight farms'),
  (12, 8, 'f deep ice');
