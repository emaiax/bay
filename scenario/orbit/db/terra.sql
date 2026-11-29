-- The master registry of worlds. Each colony replicates the worlds table, from terra or from another colony.
CREATE TABLE worlds (id integer PRIMARY KEY, name text NOT NULL);
CREATE TABLE schema_migrations (version text PRIMARY KEY);
CREATE PUBLICATION terra_pub FOR TABLE worlds;
INSERT INTO worlds VALUES
  (1, 'terra'),
  (2, 'proxima b'),
  (3, 'proxima d'),
  (4, 'barnard b'),
  (5, 'gliese 667 cc'),
  (6, 'trappist-1 d'),
  (7, 'trappist-1 e'),
  (8, 'trappist-1 f');
