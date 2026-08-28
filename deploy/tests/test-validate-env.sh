#!/bin/sh
set -eu

SCRIPT="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)/validate-env.sh"
failures=0

expect_ok() {
  name=$1
  host=$2
  url=$3
  if ! PUBLIC_HOST=$host PUBLIC_URL=$url POSTGRES_PASSWORD=test-password "$SCRIPT" >/dev/null 2>&1; then
    printf 'not ok - %s\n' "$name"
    failures=$((failures + 1))
  else
    printf 'ok - %s\n' "$name"
  fi
}

expect_fail() {
  name=$1
  host=$2
  url=$3
  if PUBLIC_HOST=$host PUBLIC_URL=$url POSTGRES_PASSWORD=test-password "$SCRIPT" >/dev/null 2>&1; then
    printf 'not ok - %s\n' "$name"
    failures=$((failures + 1))
  else
    printf 'ok - %s\n' "$name"
  fi
}

expect_ok 'accepts a bare hostname and matching HTTPS URL' 'sim.example.com' 'https://sim.example.com'
expect_ok 'accepts an sslip.io hostname' 'sim.203-0-113-10.sslip.io' 'https://sim.203-0-113-10.sslip.io'
expect_fail 'rejects an HTTP scheme in PUBLIC_HOST' 'http://sim.example.com' 'https://http://sim.example.com'
expect_fail 'rejects an HTTPS scheme in PUBLIC_HOST' 'https://sim.example.com' 'https://https://sim.example.com'
expect_fail 'rejects a slash in PUBLIC_HOST' 'sim.example.com/path' 'https://sim.example.com/path'
expect_fail 'rejects whitespace in PUBLIC_HOST' 'sim example.com' 'https://sim example.com'
expect_fail 'rejects a trailing slash in PUBLIC_URL' 'sim.example.com' 'https://sim.example.com/'
expect_fail 'rejects HTTP PUBLIC_URL' 'sim.example.com' 'http://sim.example.com'
expect_fail 'rejects a mismatched PUBLIC_URL host' 'sim.example.com' 'https://other.example.com'

if PUBLIC_HOST=sim.example.com PUBLIC_URL=https://sim.example.com POSTGRES_PASSWORD= "$SCRIPT" >/dev/null 2>&1; then
  printf 'not ok - rejects an empty POSTGRES_PASSWORD\n'
  failures=$((failures + 1))
else
  printf 'ok - rejects an empty POSTGRES_PASSWORD\n'
fi

exit "$failures"
