# DigitalOcean deployment

Production runs on one Docker Compose host. Only SSH (`22`) and Caddy (`80`/`443`)
are exposed. PostgreSQL, Redis, the Go API, and the web container stay on the
private Docker network. Caddy terminates TLS and the web container proxies
`/v1/*` to the API.

## Required host files

Never commit these files or their values:

- `/opt/sim/deploy/secrets/api.env` — unrelated API secrets and settings, mode
  `0600`. Do **not** put `DATABASE_URL`, `DATABASE_URL_DEDICATED`, or a database
  password in this file.
- `/opt/sim/deploy/.env` — `POSTGRES_PASSWORD`, `PUBLIC_HOST`, `PUBLIC_URL`, and
  `GIT_COMMIT`, mode `0600`.

`POSTGRES_PASSWORD` is the only database credential source. Compose passes the
same value to PostgreSQL and the API as `DATABASE_PASSWORD`; the API entrypoint
constructs both database URLs at runtime with URL encoding. Compose also forces
the private-network settings (`postgres:5432`, database/user `httpsms`, and
`sslmode=disable`) instead of accepting stale values from `api.env`.

For a new installation, generate and write the password without displaying it:

```sh
cd /opt/sim
umask 077
db_password=$(openssl rand -hex 32)
{
  printf 'POSTGRES_PASSWORD=%s\n' "$db_password"
  printf 'PUBLIC_HOST=%s\n' 'sim.example.com'
  printf 'PUBLIC_URL=https://%s\n' 'sim.example.com'
  printf 'GIT_COMMIT=%s\n' "$(git rev-parse HEAD)"
} >deploy/.env
unset db_password
chmod 0600 deploy/.env deploy/secrets/api.env
```

Replace `sim.example.com` in both lines with the same real hostname. Existing
PostgreSQL volumes need a database-role password rotation as well; changing only
`.env` does not alter the password stored inside an initialized database.

## HTTPS requirements and validation

`PUBLIC_HOST` must be a **bare hostname**: no `http://` or `https://`, slash, or
whitespace. `PUBLIC_URL` must be exactly `https://$PUBLIC_HOST`. The Caddy site
is explicitly labelled `https://{$PUBLIC_HOST}`, so it cannot be switched to a
plaintext site through environment configuration.

When no user-owned domain is available, use an `sslip.io` hostname resolving to
the Droplet IP, for example:

```dotenv
PUBLIC_HOST=sim.203-0-113-10.sslip.io
PUBLIC_URL=https://sim.203-0-113-10.sslip.io
```

Run the deterministic checks before deployment:

```sh
deploy/tests/test-validate-env.sh
deploy/tests/test-api-entrypoint.sh
docker compose --env-file deploy/.env -f deploy/docker-compose.production.yml run --rm deployment-validation
```

The same validation service is a startup dependency of every production
service, so invalid host/URL settings or an empty database password stop the
stack before the application or Caddy starts.

## Start or update

From `/opt/sim`:

```sh
docker compose --env-file deploy/.env -f deploy/docker-compose.production.yml up -d --build
```

Caddy obtains and renews the certificate automatically. It overwrites public
client forwarding headers with the TLS scheme and validated host before sending
traffic to nginx; nginx preserves those values when proxying API requests.
Never transmit credentials over plaintext HTTP.
