# eurovision-game

"Vote For The Winners": a Eurovision prediction game, built as one [Laravel Go](https://github.com/laravel/go) app (Inertia + React, Postgres). The porting plan is in [`docs/`](docs/README.md); framework conventions for coding agents are in [`AGENTS.md`](AGENTS.md).

## Run locally

Needs Go 1.27+, Node.js 22.18+ (or 24) and Docker.

```bash
cp .env.example .env
npm install
go run . key:generate
docker compose up -d db
go run . migrate:fresh --seed
npm run dev
```

`npm run dev` starts the Go server (under `air`), a queue worker and Vite. Open http://localhost:8000.

`migrate:fresh --seed` drops every table, migrates and runs the `development` seeder: the 2026 entries (15 in semi 1, 14 in semi 2, 5 automatic finalists), semi 1 open for voting, players `anna`, `ben`, `carla` and `dovydas` (password `password`), two groups and some picks. Use plain `go run . migrate` to keep your data. Seeders never run in production; there, migrations insert the settings row (2027, voting closed) and each season's entries.

## Run the game

There's no admin UI. Change the game with console commands: `go run . <command>` locally, `./app <command>` in the Coolify container terminal. Each prints the resulting row.

| Command | Does |
|---|---|
| `game:show` | Prints the settings and the current stage's countries. |
| `game:settings [--year=2027] [--stage=semi1\|semi2\|final] [--voting=open\|closed] [--ends-at=<RFC 3339>\|--ends-in=30m\|--no-deadline]` | Updates the settings. Options left out keep their values. |
| `countries:list [--year=2027]` | Lists a season's entries (default: the current season). |
| `countries:update <code> [--year=2027] [--in-final=true\|false] [--final-order=N] [--final-points=N]` | Updates one entry after a show. |

A season, for example:

```bash
./app game:settings --year=2027 --stage=semi1 --voting=open --ends-at=2027-05-12T19:00:00+02:00
./app countries:update se --in-final=true             # after each semi, for each qualifier
./app game:settings --stage=final --voting=open --ends-at=2027-05-16T21:00:00+02:00
./app countries:update se --final-order=3             # once the running order is drawn
./app countries:update se --final-points=340          # after the final, for every finalist
```

The leaderboard adds final points once final voting is closed and every finalist has its points. New seasons' entries arrive as a migration (`insert_countries_<year>`), never by editing a merged one, with a flag in `public/flags/` for each code (`go test ./...` fails without one). The full runbook, with an example migration, is in [Running a season](docs/06-phase-4-launch.md#running-a-season).

## Checks

```bash
test -z "$(gofmt -l .)" && go vet ./... && go test ./...
npm run types:check && npm run check && npm test && npm run build
docker build -t eurovision-game .
```

`go test ./...` needs the compose Postgres running: tests create `eurovision_test_1`, `eurovision_test_2`… next to the `eurovision` database. If `public/build` holds an older build, run `npm run build` first: rendering a page that's missing from the Vite manifest fails the page tests.

`npm test` runs the frontend unit tests with `vp test` (Vitest, bundled with Vite Plus); test files sit next to the code as `*.test.ts` and import from `vite-plus/test`.

## Frontend

The pages live in `resources/js/pages` (one per Inertia component the handlers render); their building blocks are in `components/`, `features/<area>/` and `layouts/`. Styling is MUI 5 + Emotion with the game's theme in `resources/js/theme.ts`; there's no Tailwind. Flags are served from `public/flags/<code>.svg`, so a new country needs its flag there.

Analytics are optional. Set `VITE_POSTHOG_KEY` (and optionally `VITE_POSTHOG_HOST`, default `https://eu.i.posthog.com`) when building; without a key, PostHog is never loaded. In Coolify, mark both as build variables: Vite compiles them into the bundle.

## Deploy

Coolify builds the `Dockerfile` from `main`. The container runs `migrate --force` before it serves on port 8000; the health check is `/up`. See [Phase 1](docs/03-phase-1-scaffold-and-deploy.md#5-coolify) for the resource setup.

Production configuration (set in Coolify; `APP_ENV=production`, `APP_DEBUG=false`, `SERVER_*` and `LOG_CHANNEL` come from the Dockerfile):

| Variable | Value |
|---|---|
| `APP_NAME` | `Vote For The Winners` |
| `APP_KEY` | production's own (`./app key:generate --show`); rotating it logs everyone out and voids invite links |
| `APP_URL` | the public HTTPS origin; production answers only this host (and its subdomains) and signs invite links with it |
| `DATABASE_URL` | the Coolify Postgres URL |
| `SESSION_DRIVER`, `CACHE_STORE`, `QUEUE_CONNECTION` | `database` |
| `VITE_POSTHOG_KEY`, `VITE_POSTHOG_HOST` | optional, build variables |
| `CSP_ENFORCE` | `false` (report-only Content Security Policy) until the browser console is clean, then `true` |

The app sends the security headers and `Cache-Control` itself (`headers/`); gzip is Traefik's, switched on in the Coolify application's settings. Hardening, the load check, cutover, rollback and retiring the old services are in [Phase 4](docs/06-phase-4-launch.md).
