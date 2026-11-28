#!/bin/sh
set -e

APP_PASS="${GALASH_APP_PASSWORD:-galash}"

if [ -n "${DATABASE_URL:-}" ]; then
  # Base externa (otro host, Neon, Supabase...): no se levanta postgres local.
  # ADMIN_DATABASE_URL corre el DDL si el rol de la app no alcanza.
  ADMIN_URL="${ADMIN_DATABASE_URL:-$DATABASE_URL}"
else
  PGUSER="${POSTGRES_USER:-galash}"
  PGDB="${POSTGRES_DB:-galash}"
  export PGPASSWORD="${POSTGRES_PASSWORD:-galash}"
  # El servidor temporal de initdb solo escucha por socket unix: esperar por
  # TCP garantiza que el servidor real (post-init) es el que responde.
  docker-entrypoint.sh postgres &
  until pg_isready -q -h 127.0.0.1 -U "$PGUSER" -d "$PGDB"; do sleep 1; done
  ADMIN_URL="postgres://${PGUSER}:${PGPASSWORD}@127.0.0.1:5432/${PGDB}?sslmode=disable"
  export DATABASE_URL="postgres://galash_app:${APP_PASS}@127.0.0.1:5432/${PGDB}?sslmode=disable"
fi

if [ "${SKIP_DB_INIT:-0}" != "1" ]; then
  if [ "$(psql "$ADMIN_URL" -Atc "SELECT to_regclass('public.usuarios') IS NULL")" = "t" ]; then
    psql "$ADMIN_URL" -v ON_ERROR_STOP=1 -q -f /app/init.sql
  fi
  for f in /app/migrations/*.sql; do
    psql "$ADMIN_URL" -v ON_ERROR_STOP=1 -v app_password="$APP_PASS" -q -f "$f"
  done
  if [ "$(psql "$ADMIN_URL" -Atc 'SELECT count(*) = 0 FROM usuarios')" = "t" ]; then
    psql "$ADMIN_URL" -v ON_ERROR_STOP=1 -q -f /app/synthetic.sql
  fi
fi

exec /app/auth
