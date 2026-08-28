#!/bin/sh
set -eu

: "${DATABASE_HOST:?DATABASE_HOST is required}"
: "${DATABASE_PORT:?DATABASE_PORT is required}"
: "${DATABASE_NAME:?DATABASE_NAME is required}"
: "${DATABASE_USER:?DATABASE_USER is required}"
: "${DATABASE_PASSWORD:?DATABASE_PASSWORD is required}"
: "${DATABASE_SSL_MODE:?DATABASE_SSL_MODE is required}"

case "$DATABASE_HOST" in
  *[!A-Za-z0-9.-]*) printf '%s\n' 'DATABASE_HOST contains invalid characters' >&2; exit 1 ;;
esac
case "$DATABASE_PORT" in
  ''|*[!0-9]*) printf '%s\n' 'DATABASE_PORT must be numeric' >&2; exit 1 ;;
esac
case "$DATABASE_NAME" in
  *[!A-Za-z0-9_-]*) printf '%s\n' 'DATABASE_NAME contains invalid characters' >&2; exit 1 ;;
esac
case "$DATABASE_USER" in
  *[!A-Za-z0-9_-]*) printf '%s\n' 'DATABASE_USER contains invalid characters' >&2; exit 1 ;;
esac
case "$DATABASE_SSL_MODE" in
  disable|require|verify-ca|verify-full) ;;
  *) printf '%s\n' 'DATABASE_SSL_MODE is invalid' >&2; exit 1 ;;
esac

percent_encode() {
  encoded_hex=$(printf '%s' "$1" | od -An -v -tx1 | tr -d ' \n')
  printf '%s' "$encoded_hex" | sed 's/../%&/g'
}

encoded_user=$(percent_encode "$DATABASE_USER")
encoded_password=$(percent_encode "$DATABASE_PASSWORD")
database_url="postgresql://${encoded_user}:${encoded_password}@${DATABASE_HOST}:${DATABASE_PORT}/${DATABASE_NAME}?sslmode=${DATABASE_SSL_MODE}"
export DATABASE_URL="$database_url"
export DATABASE_URL_DEDICATED="$database_url"
unset database_url encoded_password encoded_user encoded_hex

exec "$@"
