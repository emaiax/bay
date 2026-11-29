#!/bin/sh
# Subscribes this colony to the worlds of its upstream, terra or another colony, and publishes them in turn so a
# colony further out can subscribe to it. Runs once, on an empty volume.
set -eu

psql -v ON_ERROR_STOP=1 -U postgres -d orbit -c "CREATE TABLE worlds (id integer PRIMARY KEY, name text NOT NULL)"
psql -v ON_ERROR_STOP=1 -U postgres -d orbit -c "CREATE PUBLICATION ${COLONY}_pub FOR TABLE worlds"
psql -v ON_ERROR_STOP=1 -U postgres -d orbit -c \
  "CREATE SUBSCRIPTION ${COLONY}_sub CONNECTION 'host=${UPSTREAM_HOST} port=5432 user=postgres password=orbit dbname=orbit' PUBLICATION ${UPSTREAM}_pub"
