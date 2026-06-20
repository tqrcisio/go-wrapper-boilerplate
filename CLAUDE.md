# CLAUDE.md

Guidance for Claude Code working in a wrapper generated from this boilerplate.

## What this is

A small Go HTTP API that wraps a third-party system's internal endpoints (no
public API). `internal/upstream` handles auth and talks to the system;
`internal/server` is the HTTP layer (API key, routing, health); `cmd/server` is
the entry point. Config is env-only, no database, no jobs.

## Commands

```bash
go build ./...
go vet ./...
go test ./...

cp .env.example .env   # fill in real values
go run ./cmd/server
curl localhost:7000/health
```

## Architecture notes

- **Config is env-only** (`internal/config`). `Load()` reads the env once at
  startup; there is no config file. `Upstream.Configured()` gates the upstream
  routes: with the credential vars empty, those routes answer `503` and
  `/health` still runs.
- **Auth lives in the client** (`internal/upstream/client.go`). `session()`
  caches the token until a minute before it expires and relogs on demand;
  `authed()` retries once on a `401`. Every upstream call goes through `authed`
  so it inherits this. Replace `loginLocked` and the data methods with the
  reverse-engineered calls; leave the caching/relogin plumbing alone.
- **Routing splits auth** (`server.Start`). `/health` is open; everything under
  the `api` group is behind `apiKey()` (`X-API-Key` header or `?api_key=`).
- **Keep the boundary clean.** The wrapper exposes your domain vocabulary, not
  the upstream system's raw field names. JSON tags map the wire; Go fields and
  downstream responses use your names.

## Conventions

- Upstream failures map to `502`, missing credentials to `503`, bad input to
  `400`.
- `.env` is gitignored. Credentials come from the environment, never the code,
  never a commit.
