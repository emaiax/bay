-- worlds replicates, so the colonies get the frontier worlds too. outposts and missions stay on terra.
INSERT INTO worlds VALUES
  (9, 'trappist-1 g'),
  (10, 'trappist-1 h'),
  (11, 'gliese 667 cf'),
  (12, 'gliese 667 ce'),
  (13, 'barnard c');
INSERT INTO outposts VALUES
  (13, 9, 'g survey camp'),
  (14, 10, 'h edge beacon'),
  (15, 11, 'cf polar station'),
  (16, 13, 'c drift base');
INSERT INTO missions VALUES
  (11, 9, 'frontier 1', '2101-05-19'),
  (12, 11, 'frontier 2', '2103-08-24');
