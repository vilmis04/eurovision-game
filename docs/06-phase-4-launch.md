# Phase 4: launch

> **Built as** one pull request (stacked on Phase 3) holding everything the repository can: the hardening middleware and its tests, the season runbook as a feature test, configuration and the runbooks below. The steps that need Coolify, DNS or the old repositories are marked **(manual)**; nobody has done them yet. Where the build differs from the plan below (the plan's text has been corrected where the build proved it wrong):
> - **Headers live in a `headers` package**, not `security`: `headers.Security` and `headers.Caching`, both appended to the global middleware in `bootstrap/app.go`. They have to be global: Laravel Go serves `public/` before routing, so route middleware (such as `middleware.CacheHeaders` on a route) never sees those files.
> - **`X-Frame-Options: DENY`**, as the old nginx sent, instead of Laravel's `SAMEORIGIN`; `headers.Security` runs inside `SecurityHeaders`, which keeps a value that's already set. `Strict-Transport-Security: max-age=31536000` (no `includeSubDomains`) is added on HTTPS requests outside `local`; the old nginx didn't send it.
> - **CSP without a nonce.** The page has no inline scripts, so `script-src 'self'` needs none. Emotion (MUI) injects `<style>` tags at runtime, so `style-src` keeps `'unsafe-inline'`: a style nonce would need Emotion's `createCache({ nonce })` and Inertia's progress-bar styles wired to it, and browsers ignore `'unsafe-inline'` once a nonce is present, so every style tag would have to carry it. Revisit if the app ever renders user-written HTML.
> - **The CSP's PostHog hosts come from configuration.** The server reads the same `VITE_POSTHOG_KEY` / `VITE_POSTHOG_HOST` the bundle was built with (the Dockerfile copies the build arguments into the runtime image). With a PostHog Cloud host (`https://eu.i.posthog.com`), its assets host (`https://eu-assets.i.posthog.com`) is added too; with a proxied host, only its origin. `worker-src blob:` is added with analytics, for the session recorder.
> - **Report-only, then enforcing, without a deploy of code.** `CSP_ENFORCE=false` (the default) sends `Content-Security-Policy-Report-Only`; `CSP_ENFORCE=true` sends `Content-Security-Policy`. The policy is sent in every environment but `local` (so tests assert it).
> - **Compression is confirmed missing** from Laravel Go v0.3.0: its source has no gzip or `Accept-Encoding` handling. It stays at the proxy, as planned.
> - **Caching was checked, not assumed.** Laravel Go serves `public/` files with `Last-Modified` (and answers `If-Modified-Since` with `304`) but no `Cache-Control`; only packages' `/vendor/*` assets get a one-year header. `headers.Caching` adds the rules below.
> - **Request logs.** Outside `local`, Laravel Go logs each request at `debug` level ("the platform's access logs already record each request"), so with `LOG_LEVEL=info` the container log shows errors and command output but no request lines. The configuration review below says so.
> - **The load check ran locally**, not on the temporary domain (this work had no access to Coolify). Numbers and caveats are under [Load check](#load-check). The leaderboard needed no caching.
> - **The season runbook is a test.** `TestASeasonRunsOnConsoleCommandsAlone` (`tests/feature/season_test.go`) runs the table below with the console commands from the production starting point to final scores, and it was also run by hand against the development data with the built binary. `TestEveryCountryTheAppShipsHasAFlag` fails until a new season's migration has a flag for every entry.

Goal: the new app serves the real domain, the three old resources are switched off, and running a season is written down.

There's no data to move (decision: fresh database), so the cutover is a domain switch. Old accounts and groups don't carry over; tell the players before the switch that they need to sign up again.

## Production hardening

Do the checks below on the temporary domain before the switch.

### Security headers

Laravel sends `X-Frame-Options: SAMEORIGIN` and `X-Content-Type-Options: nosniff` on every response (`middleware.md#security-headers`). `headers.Security` (global middleware in `headers/security.go`) adds the rest of the old nginx's headers:

| Header | Value | When |
|---|---|---|
| `X-Frame-Options` | `DENY` | always |
| `Referrer-Policy` | `strict-origin-when-cross-origin` | always |
| `Permissions-Policy` | `camera=(), microphone=(), geolocation=()` | always |
| `Content-Security-Policy-Report-Only`, or `Content-Security-Policy` with `CSP_ENFORCE=true` | see below | outside `local` |
| `Strict-Transport-Security` | `max-age=31536000` | HTTPS requests (Traefik's `X-Forwarded-Proto`, trusted through `m.Proxies`) outside `local` |

The policy starts from the old one. With fonts and normalize bundled, `fonts.googleapis.com`, `fonts.gstatic.com` and `cdnjs.cloudflare.com` are gone:

```
default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self';
connect-src 'self'; worker-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'
```

With `VITE_POSTHOG_KEY` set, `script-src` and `connect-src` add the PostHog host and, for PostHog Cloud, its assets host; `worker-src` adds `blob:`. Vite's dev server serves scripts and a websocket from another origin, so `APP_ENV=local` gets no policy.

To go from report-only to enforcing **(manual)**: browse every page on the temporary domain (and later the real one) with the browser console open, including with analytics on. Once the console shows no `[Report Only]` CSP messages for a while, set `CSP_ENFORCE=true` in Coolify and restart. Setting it back to `false` is the rollback.

### Compression and caching

- **Compression** **(manual)**. Laravel Go v0.3.0 doesn't compress responses. Turn on gzip at the proxy: in Coolify, the application's **Advanced** settings have a gzip option (Traefik's `compress` middleware); make sure it's on. Check it after a deploy: `curl -sI -H 'Accept-Encoding: gzip' https://<domain>/build/assets/<an app-*.js file>` shows `Content-Encoding: gzip`. The main chunks are about 350 kB and 86 kB raw, 108 kB and 32 kB gzipped.
- **Caching.** `headers.Caching` (`headers/caching.go`) sets `Cache-Control` on successful `GET`/`HEAD` responses that don't have one (errors are never cached):

  | Path | `Cache-Control` | Why |
  |---|---|---|
  | `/build/assets/*` | `public, max-age=31536000, immutable` | Vite puts a content hash in every name. |
  | `/flags/*`, `/favicon.ico` | `public, max-age=86400` | Same name when the file changes. |
  | everything else (pages, Inertia responses, `/build/manifest.json`) | `private, no-cache` | Pages carry the player's data and session cookies. |

### Configuration review

**(manual)**, in Coolify, before the switch:

- `APP_ENV=production` and `APP_DEBUG=false` (both from the Dockerfile; don't override them). Debug mode shows stack traces to visitors.
- `APP_NAME=Vote For The Winners`. It also names the session cookie.
- `APP_KEY` is production's own, stored only in Coolify. Rotating it later logs everyone out and invalidates every invite link.
- `APP_URL` is the public HTTPS origin: the temporary domain now, the real domain at the switch. Invite links are absolute signed URLs built from it, and production answers only its host and that host's subdomains with anything but `400` (`middleware.md#trusting-hosts`). The clipboard button needs HTTPS.
- `SESSION_DRIVER=database`, `CACHE_STORE=database` (the throttles share it), `QUEUE_CONNECTION=database`.
- `LOG_LEVEL` unset or `info`. Request lines appear only at `debug`; set `LOG_LEVEL=debug` for a while if you want them, or rely on Traefik's access log.
- `VITE_POSTHOG_KEY` / `VITE_POSTHOG_HOST` either both unset, or set and marked as build variables.
- `CSP_ENFORCE=false` until the console is clean (see above).
- Database backups are on: a Coolify scheduled backup for the Postgres resource, with a restore tried once (restore into a scratch database, then point a local `DATABASE_URL` at it and run `go run . game:show`).
- Container logs show the migrations and no errors after a test session.

Session and CSRF cookies get `Secure` automatically on HTTPS requests (`SESSION_SECURE_COOKIE` defaults to following the request's scheme, which Traefik's forwarded headers set).

### Load check

Contest nights are the peak: everyone votes in the same few minutes, each open voting tab polls `/voting` (only `game`) every 15 seconds and each leaderboard tab polls every 15 seconds.

It ran locally on the built binary in production mode (`APP_ENV=production`, `LOG_LEVEL=info`, database sessions and cache) against the compose Postgres 17, with a small Go load generator that logs in one cookie jar per player and sends the requests the pages send (Inertia partial reloads; a vote is the `PUT` plus the `303` follow-up `GET` that Inertia makes):

- **Data:** the development seed plus 500 players in 50 groups (each player in 2 or 3 groups, so a leaderboard ranks up to 45 people) with 9 semi 1 picks each: 505 users, 1,241 memberships, about 4,500 predictions. The leaderboard was measured with the final scored, its most expensive state.
- **Contest-night shape:** 500 players, each sending a leaderboard poll, a voting poll or a vote every 5 seconds with random offsets (about 100 requests a second, three times what 500 players' 15-second polls make): leaderboard p50 4.9 ms / p95 7.1 ms / p99 8.6 ms, voting poll p95 5.1 ms, vote p95 9.1 ms / p99 10.8 ms, slowest request 26 ms, no errors.
- **Saturation:** 200 players sending requests back to back: leaderboard 845 requests a second (p50 227 ms, p95 390 ms), voting poll 1,426 a second (p95 237 ms), votes 765 a second (p95 406 ms), no errors. That's CPU-bound on the test machine.
- **Database:** at most 11 connections open at any time (the default pool), against Postgres's default `max_connections` of 100. The app used about 35 to 50 MB of memory.
- **Caveats:** one 4-vCPU, 15 GB container ran the app, Postgres and the load generator together, without TLS, Traefik or network latency. Production numbers will differ, but there's two orders of magnitude of headroom over the expected load, so the leaderboard needs no caching.

To repeat it on the temporary domain **(optional, manual)**, log in in a browser, copy the session and `XSRF-TOKEN` cookies and the `X-Inertia-Version` response header, and use `hey` (`go install github.com/rakyll/hey@latest`):

```bash
hey -z 30s -c 50 -H 'Cookie: <cookies>' -H 'X-Inertia: true' -H 'X-Inertia-Version: <version>' \
    -H 'X-Inertia-Partial-Component: Leaderboard/Show' -H 'X-Inertia-Partial-Data: players,hasResults' \
    https://new.<domain>/leaderboard
hey -z 30s -c 50 -m PUT -T application/json -d '{"pickedForFinal":false}' -H 'Cookie: <cookies>' \
    -H 'Sec-Fetch-Site: same-origin' -H 'X-Inertia: true' -H 'X-Inertia-Version: <version>' \
    https://new.<domain>/countries/<country id>/prediction
```

That's one player's session, so it measures the code paths, not many sessions. Watch the database connections in Coolify's Postgres terminal with `SELECT count(*) FROM pg_stat_activity;`. The sign-up throttle (5 an hour per address) stops scripted sign-ups.

## Cutover

All of it is **(manual)**. The repository needs no change for the switch: the domain is configuration.

1. **Announce.** Tell players about the new version and that accounts start fresh. Don't share invite links made on the temporary domain: they're signed for its host and stop working at the switch.
2. **Freeze the old app.** Make sure voting is off in the old service's settings row so nothing changes during the switch. Between seasons it already is; check it in the old database (its admin update endpoint is disabled, so this is the one place SQL is still used).
3. **Switch the domain.**
   - In Coolify, remove `https://<domain>` from the old client resource and from the auth-proxy resource (its `/api` route).
   - Set `https://<domain>` as the new application's domain, and set `APP_URL=https://<domain>` in the same step.
   - Redeploy.

   Traefik issues the certificate for the new resource. If you keep `new.<domain>` on the application as well, it still answers (it's a subdomain of `APP_URL`'s host), but its links point at the real domain; removing it is cleaner.
4. **Smoke test on the real domain:**
   - sign up and log in;
   - create a group, copy the invite (the clipboard needs HTTPS), open it in a private window and join;
   - save a pick (`./app game:settings --voting=open --ends-in=30m` first if voting is closed, then `--voting=closed` afterwards);
   - open the leaderboard;
   - check `/up` and Coolify's health status;
   - `curl -sI https://<domain>/login` shows the headers from [Security headers](#security-headers) and `Cache-Control: private, no-cache`; a `/build/assets/*` file shows the one-year header and `Content-Encoding: gzip`.
5. **Redirect the old domain.** If the old setup used a separate API domain, point it at the new app or remove it.

### Rollback

Until the old resources are deleted, rolling back is the reverse domain switch **(manual)**:

1. Remove `https://<domain>` from the new application and set its `APP_URL` back to the temporary domain; redeploy.
2. Put `https://<domain>` back on the old client and auth-proxy resources, start them and the old service and databases, and redeploy them.
3. Tell the players. Accounts created on the new app stay in its database for the next attempt.

Keep the old client, proxy, service and both databases stopped but not deleted for two weeks after the switch. Browsers that visited the new app remember `Strict-Transport-Security` for a year; the old app is served over HTTPS by the same Traefik, so that doesn't get in the way.

## Retiring the old services

All of it is **(manual)**, after the rollback window:

1. **Final backup.** `pg_dump` both old databases and store the dumps outside Coolify, for history.
2. **Delete the old resources:** the client, auth-proxy and service applications, and their databases.
3. **Clean up the repositories:**
   - In `auth-proxy`, `eurovision-game-service` and `eurovision-game-client`, add a README note pointing to this repository, for example: "Retired in <month year>. The game now runs as one Laravel Go app: https://github.com/vilmis04/eurovision-game".
   - Archive them on GitHub.
   - Remove their Coolify deploy hooks and `GHCR` images if any were published.
4. **Delete the old secrets:** `JWT_KEY`, `INTERNAL_TOKEN` and `INVITE_SECRET` stop existing with their services.

## Running a season

The admin runbook, replacing hand-written SQL. Commands run in the container's terminal in Coolify (`./app <command>`), or locally with `go run .` against a copy of the database. Each prints the resulting row.

| When | Do |
|---|---|
| Entries announced (usually March) | Add a migration `insert_countries_<year>` with every entry (below) and a flag in `public/flags/<code>.svg` for each new code. Merge it and let it deploy. Then run `./app game:settings --year=<year> --stage=semi1 --voting=closed --no-deadline`. |
| Semi-final 1 starts | `./app game:settings --voting=open --ends-at=<end of the show's voting, RFC 3339>` |
| Semi-final 1 results | `./app game:settings --voting=closed`, then `./app countries:update <code> --in-final=true` for each qualifier, then `./app game:settings --stage=semi2` |
| Semi-final 2 | Same as semi 1. |
| Final running order published | `./app countries:update <code> --final-order=<n>` for each finalist |
| Final starts | `./app game:settings --stage=final --voting=open --ends-at=<...>` |
| Final results | `./app game:settings --voting=closed`, then `./app countries:update <code> --final-points=<points>` for each finalist. Final scores appear on the leaderboard once every finalist has points. |
| Check at any time | `./app game:show`, `./app countries:list` |

For the dry run on the temporary domain **(manual)**, before any real player signs up: `./app migrate:fresh --seed --force` loads the development data (2026 entries, players `anna`, `ben`, `carla`, `dovydas`), then walk the table with year 2026. Afterwards, `./app migrate:fresh --force` (no `--seed`) puts the database back to the production starting point: 2027, voting closed, no countries. Both drop every table, so never run them once players exist.

`--ends-in=2h` works instead of `--ends-at` when it's easier. Times are stored and compared in UTC; `--ends-at` takes any offset (`2027-05-12T22:00:00+03:00` and `2027-05-12T19:00:00Z` are the same deadline). Lithuanian time is UTC+3 in May.

The entries migration, generated with `go run . make:migration insert_countries_2027` (which also adds it to `database/migrations/migrations.go`), follows `insert_game_settings_row`: plain rows with `InsertOrIgnore`, so a re-run never overwrites live data. Never edit it once merged; fix a mistake with `countries:update` or a new migration.

```go
func insertCountries2027(ctx context.Context) error {
	now := time.Now().UTC()
	entry := func(name, code, stage string, semiOrder any, artist, song string) db.Values {
		return db.Values{
			"year": 2027, "name": name, "code": code, "stage": stage, "semi_order": semiOrder,
			"is_in_final": stage == "final", "artist": artist, "song": song,
			"created_at": now, "updated_at": now,
		}
	}

	_, err := db.Table("countries").InsertOrIgnore(ctx,
		entry("Sweden", "se", "semi1", 1, "<artist>", "<song>"),
		// ...every semi 1 and semi 2 entry with its running order...
		entry("<host country>", "<code>", "final", nil, "<artist>", "<song>"),
	)

	return err
}
```

`go test ./...` then fails if a code has no flag; 41 flags from the old client are there already (no `mk` or `sk` yet).

## Acceptance criteria

- The real domain serves the new app; `/up` is green in Coolify; backups run. **(manual)**
- A season dry run (the runbook above, on the temporary domain with the development data) works without touching SQL. Covered by `TestASeasonRunsOnConsoleCommandsAlone` and a local run of the binary; the run on the temporary domain is **(manual)**.
- The old resources are deleted after the rollback window, and their repositories are archived with a pointer here. **(manual)**
