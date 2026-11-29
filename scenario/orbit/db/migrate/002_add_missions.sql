CREATE TABLE missions (
  id integer PRIMARY KEY,
  world_id integer NOT NULL REFERENCES worlds (id),
  name text NOT NULL,
  launched date NOT NULL
);
INSERT INTO missions VALUES
  (1, 2, 'first light', '2071-03-14'),
  (2, 2, 'long night', '2074-09-02'),
  (3, 3, 'close pass', '2076-01-20'),
  (4, 4, 'cold harbor', '2079-06-11'),
  (5, 5, 'red horizon', '2083-10-05'),
  (6, 6, 'warm side', '2088-04-27'),
  (7, 7, 'second home', '2090-12-01'),
  (8, 7, 'resupply 1', '2093-02-16'),
  (9, 8, 'ice core', '2095-07-30'),
  (10, 8, 'resupply 2', '2097-11-08');
