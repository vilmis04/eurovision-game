# Porting plan: one Laravel Go app

This folder plans how to replace three repositories with one Laravel Go application in this repository.

| Today | Becomes |
|---|---|
| [`auth-proxy`](https://github.com/vilmis04/auth-proxy) (Gin, signed-token cookie, `auth` table) | Laravel Go session authentication |
| [`eurovision-game-service`](https://github.com/vilmis04/eurovision-game-service) (Gin, goose migrations, JSON API) | Laravel Go handlers, models, migrations |
| [`eurovision-game-client`](https://github.com/vilmis04/eurovision-game-client) (Vite + React 18 SPA, Redux Toolkit Query, nginx) | Inertia + React pages served by the same binary |

Target: Laravel Go (`go.laravel.com`, beta, v0.3.0 at the time of writing, Go 1.27+), deployed as one container on a self-hosted Coolify instance, with one Postgres database.

## Documents

Read them in order. Each phase document ends with its acceptance criteria.

1. [Current system](01-current-system.md): what the three repositories do today, every endpoint and rule, and the bugs found while reading them. This is the parity reference.
2. [Target architecture](02-target-architecture.md): the combined application's layout, schema, routes, authentication, authorization and configuration.
3. [Phase 1: scaffold and deploy](03-phase-1-scaffold-and-deploy.md): create the app, a Dockerfile and CI, and get an empty app live on Coolify.
4. [Phase 2: backend](04-phase-2-backend.md): migrations, models, game rules, scoring, handlers, admin commands and tests.
5. [Phase 3: frontend](05-phase-3-frontend.md): port the React pages to Inertia.
6. [Phase 4: launch](06-phase-4-launch.md): production configuration, cutover and retiring the old services.

## Status

Phases 1 to 3 are built, and so is the repository side of Phase 4 (hardening, configuration, runbooks); each phase document starts with a "Built as" note. What's left is the work outside the repository, marked **(manual)** in [Phase 4](06-phase-4-launch.md): the Coolify setup from Phase 1, the domain switch, and retiring the old services.

## Decisions already made

- **Inertia for the frontend.** The pages receive their data as props from the Go handlers. Redux Toolkit Query, react-router, the login wrapper and the JSON API go away.
- **No data migration.** Production starts from an empty database; only migrations run. Old users, groups and predictions are not carried over, so everyone signs up again.
- **One deployable.** One Laravel Go binary serves pages, assets and the health check. The auth proxy, the internal token and the separate nginx client disappear.

## Decisions accepted before Phase 2

All ten proposals were accepted as written when Phase 2 started. Each is explained where it is made.

| # | Proposal | Where |
|---|---|---|
| 1 | Keep MUI + Emotion for styling and remove the Tailwind setup the Laravel Go starter ships with, so the app has one styling system. | [Phase 3](05-phase-3-frontend.md#styling) |
| 2 | Admin work (stage, voting window, countries, results) is done with console commands run in the container, not an admin UI. This matches today, where the admin update endpoint is disabled. | [Target architecture](02-target-architecture.md#administration) |
| 3 | Usernames are unique ignoring case (`Anna` and `anna` cannot both exist). Today they are case-sensitive. | [Target architecture](02-target-architecture.md#authentication) |
| 4 | Users stay logged in with "remember me" always on, so the session survives browser restarts, as the 24-hour token cookie does today. | [Target architecture](02-target-architecture.md#authentication) |
| 5 | Voting rules move to the server: the 10-pick limit per semi-final, unique final positions, the voting deadline and the current stage. Today the client is the only thing enforcing the first three. | [Target architecture](02-target-architecture.md#game-rules) |
| 6 | Ties in the final's actual result are broken by running order (`final_order`). Today their order is whatever the database returns. | [Target architecture](02-target-architecture.md#scoring) |
| 7 | Group invites become Laravel signed URLs valid for 7 days. This also fixes today's broken invite links. | [Target architecture](02-target-architecture.md#group-invites) |
| 8 | The unused "add members by username" endpoint (`PATCH /api/group/:id`) is not ported. | [Current system](01-current-system.md#known-bugs-and-gaps) |
| 9 | Production starts with the settings row for 2027 and no countries. The 2027 entries arrive as a new migration once they are announced. A development seeder loads the 2026 entries. | [Phase 2](04-phase-2-backend.md#seed-data) |
| 10 | Adopt the starter's frontend tooling (`vp check` for lint and format) instead of porting the client's ESLint setup. | [Phase 3](05-phase-3-frontend.md#tooling) |

## Open questions

Phase 2 keeps the default behaviour for each: no leaving groups or removing members, the full final ranking (unplaced countries score nothing), and PostHog stays optional (a Phase 3 concern).

- Should a user be able to leave a group, or an owner remove a member? Neither exists today, so the plan leaves them out.
- Should the final's prediction scale stay "pick a place 1 to N for every finalist", or allow a partial ranking? The plan keeps today's behaviour, where unplaced countries score nothing.
- Is PostHog analytics still wanted? The plan keeps it behind the same optional build variable.

## Risks

- **Beta framework.** Laravel Go releases before 1.0 may break APIs and configuration. Pin the `go.laravel.com` version and upgrade on purpose, using the starter's `upgrading-laravel-go` skill and the bundled `docs/upgrade.md`.
- **Docs drift.** These plans were written against v0.3.0. The framework's Markdown docs ship inside the module (`$(go env GOMODCACHE)/go.laravel.com@<version>/docs`); check the installed version's docs before using an API named here.
- **Season timing.** The next contest is in May 2027. Finish Phase 4 before the 2027 countries are announced (usually March), so the season runs on one system.
