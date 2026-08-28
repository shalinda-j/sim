#!/bin/sh
set -eu

: "${PUBLIC_HOST:?PUBLIC_HOST is required}"
: "${PUBLIC_URL:?PUBLIC_URL is required}"
: "${POSTGRES_PASSWORD:?POSTGRES_PASSWORD is required}"

case "$PUBLIC_HOST" in
  *://*|*/*|*[[:space:]]*)
    printf '%s\n' 'PUBLIC_HOST must be a bare hostname without a scheme, slash, or whitespace' >&2
    exit 1
    ;;
esac

if [ "$PUBLIC_URL" != "https://$PUBLIC_HOST" ]; then
  printf '%s\n' 'PUBLIC_URL must be exactly https://$PUBLIC_HOST' >&2
  exit 1
fi

printf '%s\n' 'Deployment environment is valid.'
