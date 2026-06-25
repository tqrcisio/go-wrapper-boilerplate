# go-wrapper-boilerplate

Starting point for a Go HTTP wrapper around a third-party system that has no
public API. It logs in with captured credentials, caches the token, relogs on
expiry, and exposes a clean JSON read interface. Used by the
`reverse-engineer-to-wrapper` skill as the scaffold for step 5 (port to a
wrapper); the reverse-engineering itself (capture, decode, validate with curl)
comes before you touch this.

Stdlib HTTP + [gin](https://github.com/gin-gonic/gin) for routing and
[godotenv](https://github.com/joho/godotenv) for local `.env` loading. No
database, no background jobs.

## Layout

```
cmd/server/main.go         entry point, graceful shutdown
internal/config            env-only config, Upstream sub-config
internal/upstream/client.go login + token cache + relogin, authed requests
internal/upstream/types.go  domain types returned downstream
internal/server            gin router, API-key middleware, health, handlers
```

## Start a new wrapper

```bash
npx degit --mode=git tqrcisio/go-wrapper-boilerplate <name>-wrapper-api
cd <name>-wrapper-api
go mod edit -module github.com/tqrcisio/<name>-wrapper-api
grep -rl go-wrapper-boilerplate . | xargs sed -i '' 's|tqrcisio/go-wrapper-boilerplate|tqrcisio/<name>-wrapper-api|g'
go mod tidy
```

Then wire in what you reverse-engineered:

1. `internal/config`: rename `Upstream` and the `UPSTREAM_*` env vars to the system.
2. `internal/upstream/client.go`: replace `loginLocked` with the captured login call and `Records` with the real data endpoint. The token caching and relogin around them stay.
3. `internal/upstream/types.go`: model the fields you actually return, with your own names.
4. `internal/server`: rename routes and handlers, drop the `records` example.
5. Search for `CHANGEME` and resolve every hit.

## Run locally

```bash
cp .env.example .env   # fill in real values
go run ./cmd/server
curl localhost:7000/health
```

Live reload during development (rebuilds on `.go` and `.html` changes, the
latter for wrappers that embed an HTML front):

```bash
go install github.com/air-verse/air@latest
air
```

## Deploy

`release.yml` runs semantic-release on push to `main`, then deploys on a
self-hosted runner: writes `.env` from GitHub Secrets and
`docker compose -f docker-compose.prod.yml up -d --build`. Set the runner label,
the image/container name, and the secrets first. The container joins the
external `elastic_internal` network so the reverse proxy reaches it by name.
