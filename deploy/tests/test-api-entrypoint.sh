#!/bin/sh
set -eu

DEPLOY_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
tmp_dir=$(mktemp -d)
trap 'rm -rf "$tmp_dir"' EXIT HUP INT TERM

cat >"$tmp_dir/capture-env" <<'CAPTURE'
#!/bin/sh
printf '%s\n' "$DATABASE_URL"
printf '%s\n' "$DATABASE_URL_DEDICATED"
CAPTURE
chmod +x "$tmp_dir/capture-env"

output=$(
  DATABASE_HOST=postgres \
  DATABASE_PORT=5432 \
  DATABASE_NAME=httpsms \
  DATABASE_USER=httpsms \
  DATABASE_PASSWORD='space /?#:@%+' \
  DATABASE_SSL_MODE=disable \
  "$DEPLOY_DIR/api-entrypoint.sh" "$tmp_dir/capture-env"
)

expected='postgresql://%68%74%74%70%73%6d%73:%73%70%61%63%65%20%2f%3f%23%3a%40%25%2b@postgres:5432/httpsms?sslmode=disable'
line1=$(printf '%s\n' "$output" | sed -n '1p')
line2=$(printf '%s\n' "$output" | sed -n '2p')

[ "$line1" = "$expected" ] || {
  printf 'not ok - DATABASE_URL is safely encoded\n' >&2
  exit 1
}
[ "$line2" = "$expected" ] || {
  printf 'not ok - DATABASE_URL_DEDICATED matches DATABASE_URL\n' >&2
  exit 1
}
printf 'ok - database URLs derive from the single password safely\n'

if DATABASE_HOST=postgres DATABASE_PORT=5432 DATABASE_NAME=httpsms \
  DATABASE_USER=httpsms DATABASE_PASSWORD= DATABASE_SSL_MODE=disable \
  "$DEPLOY_DIR/api-entrypoint.sh" "$tmp_dir/capture-env" >/dev/null 2>&1; then
  printf 'not ok - empty DATABASE_PASSWORD was accepted\n' >&2
  exit 1
fi
printf 'ok - empty DATABASE_PASSWORD is rejected\n'
