# Phase 1: scaffold and deploy

> **Built as** the starter from `github.com/laravel/go` at commit `31fc80c` (`go.laravel.com v0.3.0`, Go 1.27, Node 22), cloned without the Laravel CLI, with this document's `compose.yml`, `Dockerfile`, `docker-entrypoint.sh`, `.dockerignore`, CI workflow and `.github/dependabot.yml`. Deviations:
> - The starter's `LICENSE.md` (MIT, copyright Laravel Holdings) wasn't copied: it licenses the starter, not this game. Its `README.md` lost to this repository's, as `cp -n` intends.
> - `compose.yml`, the workflow and `dependabot.yml` use 4-space YAML indentation, because `vp check` formats YAML with the starter's `tabWidth: 4`. `vite.config.ts` adds `.claude/**` to `fmt.ignorePatterns` so the shared agent settings keep their own format.
> - `dependabot.yml` ignores `go.laravel.com`, which is upgraded on purpose (see the risks in the [README](README.md#risks)).
> - The local `docker run` below adds `--add-host=host.docker.internal:host-gateway`, which Linux needs to reach the host's Postgres.
>
> Coolify (section 5) is still to be set up by hand.

Goal: an unmodified Laravel Go starter app, built by a Dockerfile, checked by CI and running on Coolify with Postgres. Nothing game-specific yet. Doing this first proves the pipeline before there's code to debug in it.

## 1. Create the application

Prerequisites: Go 1.27+, Node.js 22.18+ (or 24), Git, Docker.

Laravel's installer downloads the starter from [github.com/laravel/go](https://github.com/laravel/go); either route gives the same files.

**With the Laravel CLI**:

```bash
curl -fsSL https://laravel.com/install.sh | sh
```

```bash
laravel new eurovision-game-scaffold --go
```

**Without it**:

```bash
git clone --depth 1 https://github.com/laravel/go eurovision-game-scaffold
```

```bash
rm -rf eurovision-game-scaffold/.git
```

Then move the scaffold into this repository, keeping `README.md`, `.claude/` and `docs/`:

```bash
cp -rn eurovision-game-scaffold/. ./
```

```bash
cp .env.example .env
```

```bash
npm install
```

```bash
go run . key:generate
```

Check the result:
- `go.mod` declares `module app`, `go 1.27` and one pinned `go.laravel.com` version. Keep it pinned; upgrades are deliberate (see the starter's `.agents/skills/upgrading-laravel-go/SKILL.md`).
- `CLAUDE.md` and `AGENTS.md` come with the starter and describe its conventions; keep them. Merge anything from this repository's `.claude/` into `.claude/` only, not into `CLAUDE.md`.
- `.agents/skills/` holds framework skills for coding agents; keep them, they point at the version-matched docs.

## 2. Local database

Add `compose.yml` with only Postgres, as the old service did:

```yaml
services:
  db:
    image: postgres:18-alpine
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: eurovision
    ports:
      - "5432:5432"
    volumes:
      - postgres-data:/var/lib/postgresql

volumes:
  postgres-data:
```

In `.env` and `.env.example`, set `DATABASE_URL=postgres://postgres:postgres@127.0.0.1:5432/eurovision?sslmode=disable`. Feature tests create `eurovision_test_1`, `eurovision_test_2`… next to it, so the user needs `CREATEDB`; the compose superuser has it.

Then run:

```bash
docker compose up -d db
```

```bash
go run . migrate
```

```bash
npm run dev
```

`npm run dev` starts the Go server under `air`, a queue worker and Vite. Open the URL it prints and check that the welcome page renders.

## 3. Dockerfile

Three stages: Node builds `public/build`, Go builds a static binary, and a small Alpine image runs both. Alpine rather than distroless, because the entrypoint needs a shell to run migrations first and Coolify's terminal needs one for admin commands.

```dockerfile
# syntax=docker/dockerfile:1.7

FROM node:22-alpine AS assets
WORKDIR /app
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY . .
# VITE_* values are compiled into the bundle; mark them "build variable" in Coolify.
ARG VITE_POSTHOG_KEY
ARG VITE_POSTHOG_HOST
RUN npm run build

FROM golang:1.27-alpine AS binary
WORKDIR /app
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:3.22 AS runtime
RUN addgroup -S app && adduser -S -G app -H app
WORKDIR /app
COPY --from=binary /out/app ./app
COPY --from=assets /app/public ./public
COPY --chown=app:app storage ./storage
COPY --chmod=755 docker-entrypoint.sh ./docker-entrypoint.sh
USER app
ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    LOG_CHANNEL=stderr
EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=3s --start-period=20s \
    CMD wget -qO- http://127.0.0.1:8000/up || exit 1
ENTRYPOINT ["./docker-entrypoint.sh"]
```

`docker-entrypoint.sh`:

```sh
#!/bin/sh
set -eu

./app migrate --force
exec ./app "$@"
```

Notes:
- **Image tags.** Match the `golang` tag to `go.mod`, and the `node` tag to the `engines` field in `package.json`.
- **What the binary holds.** It embeds the views, migrations and seeders. It reads `public/` (Vite's manifest and the flags) and writes to `storage/` at run time (`deployment.md#what-goes-on-the-server`). `storage/` keeps only logs and caches here; uploads aren't used.
- **Migrations at startup.** `migrate --force` runs on every start under a database lock, so two containers starting together still run each migration once (`deployment.md#running-migrations`). A failing migration stops the container, so Coolify marks the deploy failed instead of serving a half-migrated database.
- **Health checks.** `/up` answers before any middleware on any host (`routing.md#the-health-route`), so the container health check and Coolify's need no `Host` header.
- **Admin commands.** `exec ./app "$@"` lets `docker run <image> game:show` run them.

`.dockerignore`:

```
.git
.env
node_modules
public/build
public/hot
storage/logs/*
storage/framework/air*
bootstrap/ssr
docs
```

Check locally:

```bash
docker build -t eurovision-game .
```

```bash
docker run --rm -p 8000:8000 --add-host=host.docker.internal:host-gateway --env-file .env -e DATABASE_URL=postgres://postgres:postgres@host.docker.internal:5432/eurovision?sslmode=disable -e APP_ENV=local eurovision-game
```

## 4. CI

`.github/workflows/ci.yml`, on pull requests and pushes to `main`:

```yaml
name: CI

on:
  pull_request:
  push:
    branches: [main]

jobs:
  go:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:18-alpine
        env:
          POSTGRES_USER: postgres
          POSTGRES_PASSWORD: postgres
          POSTGRES_DB: eurovision
        ports: ["5432:5432"]
        options: >-
          --health-cmd "pg_isready -U postgres"
          --health-interval 5s --health-timeout 5s --health-retries 10
    env:
      DATABASE_URL: postgres://postgres:postgres@127.0.0.1:5432/eurovision?sslmode=disable
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - run: test -z "$(gofmt -l .)"
      - run: go vet ./...
      - run: go test ./...

  frontend:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: 22
          cache: npm
      - run: npm ci
      - run: npm run types:check
      - run: npm run check
      - run: npm run build

  docker:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: docker/setup-buildx-action@v3
      - uses: docker/build-push-action@v6
        with:
          context: .
          push: false
          cache-from: type=gha
          cache-to: type=gha,mode=max
```

Tests don't need a Vite build: without one, the `vite` helper writes a comment and pages still render (`vite.md#vite-in-tests`). Add `.github/dependabot.yml` for `gomod`, `npm`, `github-actions` and `docker`, as the old repositories had.

## 5. Coolify

Coolify builds from this repository, as the old repositories were deployed. No image is pushed by hand.

1. **Database.** Create a Postgres **18** resource in the project (image `postgres:18-alpine`, as in `compose.yml` and CI). Check that its persistent storage is mounted at `/var/lib/postgresql`: from 18 on, the image no longer keeps its data in `/var/lib/postgresql/data`, and a volume mounted there won't hold the database. Note its internal URL. Keep the old databases running until Phase 4.
2. **Application.** Create an application from this GitHub repository with the **Dockerfile** build pack and branch `main`. Port **8000**.
3. **Domain.** Use a temporary domain for now (for example `https://new.<domain>`). The real domain moves over in Phase 4.
4. **Health check.** Path `/up`, port `8000`.
5. **Environment variables:**

   | Variable | Value | Notes |
   |---|---|---|
   | `APP_NAME` | `Vote For The Winners` | |
   | `APP_KEY` | output of `go run . key:generate --show` | A new key, not the local one. Secret. |
   | `APP_URL` | the temporary domain | |
   | `DATABASE_URL` | the internal Postgres URL | Add `?sslmode=disable` on Coolify's internal network if the database has no TLS. Secret. |
   | `SESSION_DRIVER` | `database` | |
   | `CACHE_STORE` | `database` | |
   | `QUEUE_CONNECTION` | `database` | |
   | `VITE_POSTHOG_KEY`, `VITE_POSTHOG_HOST` | optional | Mark both as build variables. |
   | `CSP_ENFORCE` | `false` | Added in Phase 4: the Content Security Policy stays report-only until this is `true` ([Phase 4](06-phase-4-launch.md#security-headers)). |

   `APP_ENV`, `APP_DEBUG`, `SERVER_HOST`, `SERVER_PORT` and `LOG_CHANNEL` come from the Dockerfile.

6. **Auto-deploy.** Enable deploy on push to `main`.

There's no queue worker or scheduler to run: nothing is queued, and the voting deadline is checked on each request rather than by a scheduled task. If one is added later, run a second resource from the same image with the command `queue:work`, and a Coolify scheduled task running `./app schedule:run` every minute (`deployment.md#queue-workers-and-the-scheduler`).

## Acceptance criteria

- `npm run dev` serves the starter's welcome page locally against the compose Postgres.
- CI is green on a pull request: gofmt, vet, tests, types, `vp check`, Vite build, Docker build.
- The Coolify deploy is healthy and `https://new.<domain>/up` answers `200`.
- The container log shows the migrations applied on the first start and nothing to apply on a restart.
- `./app list` runs in Coolify's terminal for the container.
