# eurovision-game

"Vote For The Winners": a Eurovision prediction game, built as one [Laravel Go](https://github.com/laravel/go) app (Inertia + React, Postgres). The porting plan is in [`docs/`](docs/README.md); framework conventions for coding agents are in [`AGENTS.md`](AGENTS.md).

## Run locally

Needs Go 1.27+, Node.js 22.18+ (or 24) and Docker.

```bash
cp .env.example .env
npm install
go run . key:generate
docker compose up -d db
go run . migrate
npm run dev
```

`npm run dev` starts the Go server (under `air`), a queue worker and Vite. Open http://localhost:8000.

## Checks

```bash
test -z "$(gofmt -l .)" && go vet ./... && go test ./...
npm run types:check && npm run check && npm run build
docker build -t eurovision-game .
```

`go test ./...` needs the compose Postgres running: tests create `eurovision_test_1`, `eurovision_test_2`… next to the `eurovision` database.

## Deploy

Coolify builds the `Dockerfile` from `main`. The container runs `migrate --force` before it serves on port 8000; the health check is `/up`. See [Phase 1](docs/03-phase-1-scaffold-and-deploy.md#5-coolify).
