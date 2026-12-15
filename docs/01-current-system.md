# Current system

This is the reference for feature parity. It describes what the three repositories do as of their latest `master`/`main` commits, including the behaviour that the port deliberately changes (see [Known bugs and gaps](#known-bugs-and-gaps)).

## Architecture

```
browser ──▶ Coolify (Traefik)
              ├── https://<domain>/      ──▶ client (nginx, static SPA)
              └── https://<domain>/api   ──▶ auth-proxy ──▶ service ──▶ Postgres (game tables)
                                                 └──────────────────▶ Postgres (auth table)
```

- **auth-proxy** handles `/api/auth/*` itself. Every other `/api/*` request needs a valid `access_token` cookie (HS256 token, 24 h by default). The proxy then forwards the request with `user: <username>` and `X-Internal-Token: <INTERNAL_TOKEN>` and strips the cookie.
- **service** trusts the `user` header only when `X-Internal-Token` matches. It must not be reachable from outside.
- **client** is a static build served by nginx; it calls `/api` with `credentials: include`.

## Repositories

| Repository | Stack | Size |
|---|---|---|
| `auth-proxy` | Go, Gin, `golang-jwt`, bcrypt, `database/sql` + `lib/pq`, embedded SQL migrations | ~2.3k lines of Go with tests |
| `eurovision-game-service` | Go 1.24, Gin, `lib/pq`, goose (embedded), sqlmock tests | ~4.1k lines of Go with tests, ~0.3k of SQL |
| `eurovision-game-client` | React 18, TypeScript 5.3, Vite 5, MUI 5 + Emotion, Redux Toolkit Query, react-router 6, Formik + Yup, dayjs, PostHog, Vitest + MSW | ~4.5k lines of TypeScript |

## HTTP surface

### auth-proxy (`/api/auth`)

| Method and path | Behaviour |
|---|---|
| `GET /api/auth/is-authenticated` | `200` with the username as plain text, or `401`. |
| `POST /api/auth/sign-up` | Body `{username, password, repeatPassword}`. Validates, creates the user, sets the cookie, `201 {username}`. `409` when the username is taken. Rate limit: 5 per hour per IP, burst 3. |
| `POST /api/auth/login` | Body `{username, password}`. `200 {username}` and sets the cookie, or `401 "incorrect username or password"`. Unknown users cost the same bcrypt work. Rate limit: 10 per minute per IP, burst 5. |
| `POST /api/auth/logout` | Clears the cookie, `200`. |
| `GET /healthz`, `GET /readyz` | Liveness, and readiness with a database ping. |

Validation:
- Username: 3 to 32 characters, valid UTF-8, no leading or trailing whitespace, printable characters or spaces only. Stored as typed; uniqueness is case-sensitive.
- Password: 10 to 72 bytes. The client's own form only asks for 8 characters, so 8 and 9 fail on the server.

Other behaviour:
- **Cookie:** `Secure; HttpOnly; SameSite=Lax`.
- **Origin check:** state-changing requests from an origin that isn't allowed get `403`.
- **CORS:** only needed for the two-subdomain layout.

### service (`/api`)

Every route except `/api/health` needs the proxy's headers. `user` below means the username the proxy forwarded.

| Method and path | Who | Behaviour |
|---|---|---|
| `GET /api/health` | anyone | `200` when the database answers, `503` otherwise. |
| `GET /api/admin` | user | The single settings row: `{year, gameType, isVotingActive, votingEnd}`. |
| `PATCH /api/admin` | — | Commented out ("until admin portal is implemented"). |
| `GET /api/country/:year?gameType=&name=` | user | Countries of a year. `gameType=final` returns `isInFinal` countries ordered by `orderFinal`; `semi1`/`semi2` returns that semi ordered by `orderSemi`; `name` returns one country. Fields: `name, code, artist, song, orderSemi, orderFinal`. |
| `POST /api/country/` | admin | Creates a country in the configured year. |
| `PATCH /api/country/:year/:name` | admin | Updates `score`, `isInFinal`, `orderSemi`, `orderFinal` (any subset). |
| `DELETE /api/country/:year/:name` | admin | Deletes exactly one matching row. |
| `GET /api/score/` | user | First creates the user's missing score rows for every country of the year (idempotent). Then returns `[{country, inFinal, position}]`: the current semi's rows during a semi, or the finalists' rows during the final. |
| `PATCH /api/score/` | user | Body `{country, inFinal, position}`. `403` unless voting is active. During the final it sets `position`, otherwise `inFinal`. |
| `GET /api/group/?id=` | user | Groups the user is a member of (one group with `id`): `[{id, name, members[], owner, dateCreated}]`. |
| `POST /api/group/` | user | Body `{name}`. Trimmed, 1 to 20 characters, unique per owner (`409`). The owner becomes the first member. Returns the new id. |
| `PATCH /api/group/:id` | owner | Body `{members[]}`. Adds usernames to the member list. Not used by the client. |
| `DELETE /api/group/:id` | owner | Deletes the group. |
| `POST /api/group/:id/generate-invite` | owner | Returns an invite code as text, valid for 7 days. |
| `POST /api/group/join` | user | Body `{inviteCode}`. Verifies the code and adds the user to the group (idempotent). |
| `GET /api/group/leaderboard?id=` | user | `{groups: {id: name}, playerList: [{name, score, position}]}` for the members of all the user's groups, or of group `id`. |

Admins are the usernames listed in `ADMIN_USERS`.

## Data model

Two databases, joined only by username strings.

```
auth(id, username UNIQUE, password)                                    -- auth-proxy database

admin_config(id = 1, year, gameType, isVotingActive, votingEnd)        -- service database
country(id, name, code, year, gametype, score, isinfinal, artist, song, ordersemi, orderfinal)
        UNIQUE (year, name)
score(id, country, year, gametype, "user", infinal, position)
        UNIQUE ("user", country, year)
"group"(id, name, owner, members TEXT[], datecreated)
        UNIQUE (owner, name)
```

- `country.gametype` is the show the country performs in: `semi1`, `semi2`, or `final` for the automatic qualifiers (host and Big Five), which are seeded with `isinfinal = true`.
- `country.score` is the country's points in the actual final, entered by an admin after the show.
- `score` holds a user's predictions, keyed by username and country name.

Seed migrations hold the settings row (2026, `semi1`, voting off) and the 2024, 2025 and 2026 entries (2026: 15 in semi 1, 14 in semi 2, 5 automatic finalists).

## Game rules

- **Stages.** The settings row's `gameType` is the current stage: `semi1`, `semi2` or `final`. Admins switch it by hand.
- **Voting window.** `isVotingActive` opens and closes voting. `votingEnd` is shown as a countdown in the client, which disables voting when it passes. The server only checks `isVotingActive`.
- **Semi-final picks.** During a semi the user toggles "Top 10" on that semi's countries. The client allows at most 10 picks per semi.
- **Final picks.** During the final the user assigns a place from 1 to N (N = number of finalists) to finalists, one country per place. The client disables places already used and lets the user clear a place (0).
- **Ordering on the voting page.** Client-side, by running order (default), by the user's picks, or alphabetically, kept in `?orderBy=`.

## Scoring

Computed on every leaderboard request (`score.Service.CalculateTotalScore`) for the configured year:

1. **Semi points:** 5 for each country the user picked "Top 10" that is now a finalist (`isinfinal`).
2. **Final points:** counted only when the stage is `final` and voting is closed (see gap 11 below).
   - **Actual ranking:** finalists sorted by `country.score`, highest first; place = index + 1. The sort is stable, but the input order is whatever the database returns, so ties are not deterministic.
   - **Points per finalist:** for each finalist the user placed (position ≠ 0), let d = |actual place − predicted place|:
     - d = 0 on the winner: 25
     - d = 0 elsewhere: 12
     - d = 1: 8
     - d = 2: 5
     - d = 3: 3
     - d = 4: 2
     - d = 5: 1
     - d > 5: 0
3. **Total** = semi points + final points.

## Groups and leaderboard

- A group has an owner, a name and a member list (usernames). Only the owner sees the invite link and can delete the group.
- **Leaderboard:**
  - **Players:** every distinct member across the user's groups, or one group's members.
  - **Positions:** dense rank, so equal scores share a place and the next score takes the next place.
  - **Filter:** the response also carries `{groupId: name}` for the group picker.
  - **No ranking:** the client shows "no results" when every score is 0.
  - **Refresh:** the client polls every 15 seconds. The groups page polls every 60 seconds; the voting page polls the settings every 15 seconds.

## Client pages

| Path | Page | Data |
|---|---|---|
| `/login`, `/sign-up` | Login, SignUp | auth endpoints; `?invite=` carries an invite through login |
| `/voting` (default after login) | Voting | settings, countries, scores; vote drawers |
| `/groups` | Groups list + create dialog | groups |
| `/groups/:id` | Group view: members, invite link, delete, logout menu | group, invite |
| `/groups/join/:inviteCode` | Join confirmation (outside the logged-in layout) | auth check, join |
| `/leaderboard` | Leaderboard with group filter | leaderboard |

Shared UI:
- **Layout:** bottom navigation (Groups, Voting, Leaders) and a per-page background gradient.
- **Feedback:** toast (snackbar) and an error overlay.
- **Look:** MUI theme (purple palette, Poppins), flag SVGs in `public/flags`.
- **Analytics:** optional, PostHog via `VITE_POSTHOG_KEY`.

## Configuration

| Service | Environment |
|---|---|
| auth-proxy | `JWT_KEY`, `DATABASE_URL`, `SERVICE_URL`, `INTERNAL_TOKEN`, `PORT`, `JWT_TTL`, `COOKIE_DOMAIN`, `ALLOWED_ORIGINS`, `TRUSTED_PROXIES`, `GIN_MODE` |
| service | `PORT`, `INTERNAL_TOKEN`, `INVITE_SECRET`, `ADMIN_USERS`, `DATABASE_URL`, `DB_SSLMODE`, `DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`, `DB_CONN_MAX_LIFETIME`, `DB_CONN_MAX_IDLE_TIME`, `DB_CONNECT_TIMEOUT` |
| client (build time) | `VITE_BASE_URL`, `VITE_POSTHOG_KEY`, `VITE_POSTHOG_HOST` |

## Known bugs and gaps

Found while reading the code. The port fixes each one or drops the feature, as noted.

1. **Invite links cannot work.** The service issues `base64url("<id>:<expiry>").base64url(<hmac>)`. The client's `decodeInvite` instead expects `btoa("<name>:x:<id>:y")` with four parts. Every real invite therefore shows "Invalid invitation link", and the login page drops it. *Port: signed URLs rendered by the server; no client-side decoding.*
2. **Voting rules are not enforced on the server.** `PATCH /api/score/` checks only that voting is active and that a score row exists for that country and year. So a request can:
   - pick more than 10 countries in a semi;
   - give two finalists the same place, or a place outside 1 to N;
   - vote after `votingEnd`;
   - change an earlier semi's picks during a later semi;
   - place a non-finalist during the final.

   *Port: all of these become server rules.*
3. **Deleting someone else's group answers `200`.** The query filters by owner, so nothing is deleted, but the client reports success. *Port: `403`.*
4. **`PATCH /api/group/:id` adds any string as a member**, including names of users that don't exist. Nothing calls it. *Port: not ported.*
5. **Final tie order is undefined** (see [Scoring](#scoring)). *Port: ties broken by running order in the final.*
6. **Password minimum differs:** the client asks for 8, the proxy requires 10. *Port: one rule, on the server.*
7. **Users are keyed by username strings** across tables, with no foreign keys. A user can't be renamed or removed cleanly. *Port: `user_id` foreign keys.*
8. **No admin interface.** Stage, voting window, country results and new seasons change through SQL or new migrations. *Port: console commands.*
9. **Rate limits are in memory, per instance.** *Port: Laravel's throttling on the shared cache store.*
10. **A group page for a non-member spins forever.** `GET /api/group/?id=` returns an empty list, and the page waits for data. *Port: `404`.*
11. **Final points can be awarded before the results exist.** Final points count as soon as the stage is `final` and voting is closed. Until an admin enters each finalist's `score`, every score is 0 and the "actual" ranking is the database's row order. *Port: final points count only once every finalist has a result.*
