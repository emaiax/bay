# lua, the snapshot of terra_data and archive_data, as the real stack pulls one from a registry instead of copying 10GB.
# Built from db/terra.sql and the first two migrations, so make migrate still has 003 to apply after a restore.

FROM postgres:16-alpine AS terra
USER postgres
COPY --chown=postgres terra.sql migrate/001_add_outposts.sql migrate/002_add_missions.sql /seed/
# A restored data directory skips the init of the entrypoint, so the password, pg_hba and listen_addresses that the
# colonies need are set here.
RUN set -eu; \
  echo orbit > /tmp/pw; \
  initdb -D /tmp/pgdata -U postgres --pwfile=/tmp/pw --auth-local=trust --auth-host=scram-sha-256; \
  echo "host all all all scram-sha-256" >> /tmp/pgdata/pg_hba.conf; \
  echo "listen_addresses = '*'" >> /tmp/pgdata/postgresql.conf; \
  pg_ctl -D /tmp/pgdata -o "-c listen_addresses=''" -w start; \
  psql -v ON_ERROR_STOP=1 -U postgres -c "CREATE DATABASE orbit"; \
  psql -v ON_ERROR_STOP=1 -U postgres -d orbit -f /seed/terra.sql; \
  for v in 001_add_outposts 002_add_missions; do \
    { cat "/seed/$v.sql"; echo "INSERT INTO schema_migrations VALUES ('$v');"; } | psql -v ON_ERROR_STOP=1 -U postgres -d orbit -1 -f -; \
  done; \
  pg_ctl -D /tmp/pgdata -m fast -w stop; \
  tar czf /tmp/terra_data.tar.gz -C /tmp/pgdata .

# The objects of archive, the object storage: one chart per world.
FROM busybox:1.36
COPY --from=terra /tmp/terra_data.tar.gz /snapshot/
RUN set -eu; \
  mkdir -p /tmp/s3/orbit-charts/worlds; \
  for w in terra proxima-b proxima-d barnard-b gliese-667-cc trappist-1-d trappist-1-e trappist-1-f; do echo "$w" > "/tmp/s3/orbit-charts/worlds/$w.txt"; done; \
  tar czf /snapshot/archive_data.tar.gz -C /tmp/s3 .; \
  rm -rf /tmp/s3
