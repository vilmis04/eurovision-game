# Phase 4: launch

Goal: the new app serves the real domain, the three old resources are switched off, and running a season is written down.

There's no data to move (decision: fresh database), so the cutover is a domain switch. Old accounts and groups don't carry over; tell the players before the switch that they need to sign up again.

## Production hardening

Do these on the temporary domain before the switch.

### Security headers

nginx in the client added headers that Laravel Go doesn't send by default.

Laravel already sends `X-Frame-Options: SAMEORIGIN` and `X-Content-Type-Options: nosniff` on every response (`middleware.md#security-headers`).

Add a small global middleware (for example `security.Headers{}` in a `security` package, appended in `bootstrap/app.go`) for the rest:
- `Referrer-Policy: strict-origin-when-cross-origin`
- `Permissions-Policy: camera=(), microphone=(), geolocation=()`
- `Content-Security-Policy-Report-Only`, starting from the old policy. With fonts and normalize served locally, `fonts.googleapis.com`, `fonts.gstatic.com` and `cdnjs.cloudflare.com` can go; keep the PostHog hosts if analytics stays. Vite's dev server needs a looser policy, so send the header only outside the `local` environment.

Move the CSP from report-only to enforcing once the browser console stays clean for a while.

### Compression and caching

- **Compression.** Laravel Go v0.3.0 doesn't document response compression. The old client's nginx gzipped assets. Enable compression at the proxy instead: Coolify's application setting for gzip (Traefik's `compress` middleware).
- **Caching.** Check the `Cache-Control` header on `/build/assets/*` responses. Hashed assets should be cacheable for a year; if they aren't, add a `middleware.CacheHeaders` rule for that path or set it at the proxy. Inertia page responses must not be cached.

### Configuration review

- `APP_ENV=production` and `APP_DEBUG=false`. Debug mode shows stack traces to visitors.
- `APP_KEY` is production's own, stored only in Coolify.
- `APP_URL` is the real domain at switch time. Production answers only that host (`middleware.md#trusting-hosts`), so update it in the same step as the domain.
- Database backups are on: a Coolify scheduled backup for the Postgres resource, with a restore tried once.
- Container logs show request logs and no errors after a test session.

### Load check

Contest nights are the peak: everyone votes in the same few minutes and the leaderboard polls every 15 seconds.

Before launch, run a quick load test on the temporary domain, for example with `k6` or `hey`:
- logged-in `GET /leaderboard` at the expected concurrency;
- `PUT` predictions at the expected concurrency.

Watch database connections and response times. The leaderboard does a fixed number of queries per request regardless of member count (Phase 2, slice 7); if it's still slow, cache the finalists per request cycle before reaching for more.

## Cutover

1. **Announce.** Tell players about the new version and that accounts start fresh.
2. **Freeze the old app.** With the old service's admin config, set voting off so nothing changes during the switch.
3. **Switch the domain.**
   - In Coolify, remove the domain from the old client and auth-proxy resources.
   - Set `https://<domain>` on the new application, and update `APP_URL`.
   - Redeploy.

   Traefik issues the certificate for the new resource.
4. **Smoke test on the real domain:**
   - sign up and log in;
   - create a group, open the invite in a private window and join;
   - save a pick;
   - open the leaderboard;
   - check `/up`.
5. **Redirect the old domain.** If the old setup used a separate API domain (layout B), point it at the new app or remove it.

### Rollback

Until the old resources are deleted, rolling back is the reverse domain switch. Keep the old client, proxy, service and both databases stopped but not deleted for two weeks after the switch.

## Retiring the old services

After the rollback window:

1. **Final backup.** `pg_dump` both old databases and store the dumps outside Coolify, for history.
2. **Delete the old resources:** the client, auth-proxy and service applications, and their databases.
3. **Clean up the repositories:**
   - In `auth-proxy`, `eurovision-game-service` and `eurovision-game-client`, add a README note pointing to this repository.
   - Archive them on GitHub.
   - Remove their Coolify deploy hooks and `GHCR` images if any were published.
4. **Delete the old secrets:** `JWT_KEY`, `INTERNAL_TOKEN` and `INVITE_SECRET` stop existing with their services.

## Running a season

The admin runbook, replacing hand-written SQL. Commands run in the container's terminal in Coolify, or locally with `go run .` against a copy of the database.

| When | Do |
|---|---|
| Entries announced (usually March) | Add a migration `insert_countries_<year>` with every entry: semi countries with `stage` and `semi_order`, automatic finalists with `stage: final, is_in_final: true`. Merge it and let it deploy. Then run `./app game:settings --year=<year> --stage=semi1 --voting=closed --no-deadline`. |
| Semi-final 1 starts | `./app game:settings --voting=open --ends-at=<end of the show's voting, RFC 3339, UTC>` |
| Semi-final 1 results | `./app game:settings --voting=closed`, then `./app countries:update <code> --in-final=true` for each qualifier, then `./app game:settings --stage=semi2` |
| Semi-final 2 | Same as semi 1. |
| Final running order published | `./app countries:update <code> --final-order=<n>` for each finalist |
| Final starts | `./app game:settings --stage=final --voting=open --ends-at=<...>` |
| Final results | `./app game:settings --voting=closed`, then `./app countries:update <code> --final-points=<points>` for each finalist. Final scores appear on the leaderboard once every finalist has points. |
| Check at any time | `./app game:show`, `./app countries:list` |

Times are stored and compared in UTC. Lithuanian time is UTC+3 in May, so a 22:00 local deadline is `19:00Z`.

## Acceptance criteria

- The real domain serves the new app; `/up` is green in Coolify; backups run.
- A season dry run (the runbook above, on the temporary domain with the development data) works without touching SQL.
- The old resources are deleted after the rollback window, and their repositories are archived with a pointer here.
