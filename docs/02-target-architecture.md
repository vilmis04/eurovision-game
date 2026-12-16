# Target architecture

One Laravel Go application in this repository: Go handlers render Inertia + React pages, and one Postgres database holds users, sessions and the game. Framework references below point at the guides bundled with `go.laravel.com` (`docs/<guide>.md` inside the module).

```
browser ──▶ Coolify (Traefik, HTTPS) ──▶ app container (Laravel Go binary, :8000)
                                            ├── pages (Inertia), assets (public/), /up
                                            └──▶ Postgres (users, sessions, cache, game tables)
```

## What goes away

| Today | Replaced by |
|---|---|
| auth-proxy, `JWT_KEY`, the `access_token` cookie, `/api/auth/*` | `auth.Session` middleware, database sessions, login and sign-up handlers |
| `INTERNAL_TOKEN`, the `user` header, "service must not be public" | Nothing: one process, the logged-in user comes from the session |
| Origin guard, CORS, `COOKIE_DOMAIN`, `ALLOWED_ORIGINS` | Same-origin pages and Laravel's CSRF protection |
| `INVITE_SECRET` and the hand-rolled HMAC invite | Signed URLs, signed with `APP_KEY` (`urls.md`) |
| `ADMIN_USERS` and the admin HTTP endpoints | Console commands (see [Administration](#administration)) |
| goose and SQL migration files | Laravel Go migrations (`migrations.md`) |
| The JSON API, Redux Toolkit Query, react-router, `<Auth>` | Inertia props, links and forms |
| nginx, its security headers, cache rules and gzip | The binary serves `public/` with the `headers` middleware's security and cache headers; Traefik compresses (see [Phase 4](06-phase-4-launch.md#production-hardening)) |
| In-memory rate limits | `middleware.Throttle` and `rate.Hit` on the shared cache (`rate-limiting.md`) |

## Project layout

The Laravel Go starter (`laravel new --go`) provides the skeleton; this lists what the game adds or changes. The Go module is always named `app`.

```
bootstrap/app.go            options: middleware, Inertia shared props, proxies, password rule
headers/                    global middleware: security headers and CSP, Cache-Control
services/services.go        settings read from the environment (analytics host for the CSP, CSP_ENFORCE)
routes/web.go               every page and action (routes/api.go stays empty)
handlers/
  sessions/                 login page, login, logout              Create, Store, Destroy
  registrations/            sign-up page, sign-up                  Create, Store
  voting/                   voting page                            Show
  predictions/              save one prediction                    Update
  groups/                   list, create, show, delete             Index, Store, Show, Destroy
  memberships/              join confirmation, join                Create, Store
  leaderboard/              leaderboard page                       Show
models/
  user.go                   User, CurrentUser
  game_setting.go           GameSetting, Stage, CurrentGameSetting, IsVotingOpen
  country.go                Country
  prediction.go             Prediction
  group.go                  Group and its abilities (ViewGroup, DeleteGroup, InviteToGroup)
scoring/                    pure scoring functions and their unit tests
actions/leaderboard.go      loads members and predictions, scores and ranks them
commands/                   admin commands; schedule.go stays empty
database/migrations/        schema and the settings row
database/seeders/           development data only (2026 entries, demo users and groups)
database/factories/         User, Group, Country, Prediction
resources/js/               Inertia pages, layout, components, theme
public/flags/               flag SVGs (moved from the client)
tests/feature/              HTTP feature tests
Dockerfile, docker-entrypoint.sh
```

The starter's `AGENTS.md` conventions apply: resource handlers with `Index/Show/Create/Store/Edit/Update/Destroy`, policies next to their model, no repository layer.

## Schema

All tables are created by migrations. Production starts empty, so there's no legacy schema to adopt.

```
users
  id, username varchar(32), password, remember_token null, created_at, updated_at
  UNIQUE (lower(username))                                  -- raw index, see below

game_settings                                               -- exactly one row, id = 1
  id, year int, stage enum(semi1, semi2, final), is_voting_active bool,
  voting_ends_at timestamp null, created_at, updated_at
  CHECK (id = 1)

countries
  id, year int, name varchar(64), code varchar(8), stage enum(semi1, semi2, final),
  artist, song, semi_order int null, final_order int null,
  is_in_final bool default false, final_points int null, created_at, updated_at
  UNIQUE (year, name), UNIQUE (year, code), INDEX (year, stage)

predictions
  id, user_id → users (cascade), country_id → countries (cascade), year int,
  picked_for_final bool default false, final_place int null, created_at, updated_at
  UNIQUE (user_id, country_id)
  UNIQUE (user_id, year, final_place) WHERE final_place IS NOT NULL   -- raw index

groups
  id, owner_id → users (cascade), name varchar(20), created_at, updated_at
  UNIQUE (owner_id, name)

group_user                                                  -- belongs_to_many join table
  group_id → groups (cascade), user_id → users (cascade), created_at
  UNIQUE (group_id, user_id)
```

Plus the starter's framework tables: `sessions`, `cache` and `cache_locks`, and `jobs`. Keep `jobs` even though nothing is queued yet; it's free and keeps the starter's defaults.

Notes:
- **Names.** `stage` replaces `gameType`, `final_points` replaces `country.score`, and `predictions` replaces the `score` table. The old names collided: `score` meant a prediction in one table and a result in another.
- **Constraints the schema builder can't express.** `lower(username)` and the partial unique index on `final_place` are written with `db.Exec(ctx, "CREATE UNIQUE INDEX ...")` inside the migration. The partial index is the database's backstop for "one country per place"; the handler checks it first so the user gets a readable error.
- **Timestamps.** The schema builder's `Timestamp` is Postgres `timestamp(6) without time zone`; the app reads and writes UTC, so `voting_ends_at` holds a UTC time.
- **Why `predictions.year` exists.** It duplicates `countries.year` so that index can be written; the handler copies it from the country.
- **Integer `final_points`.** This is integer points in the final, `NULL` until results are entered.

## Models and relationships

```go
type User struct {
	ID            int64     `json:"id"`
	Username      string    `json:"username"`
	Password      string    `json:"-"`
	RememberToken *string   `json:"-"`
	CreatedAt     time.Time `json:"-"`
	UpdatedAt     time.Time `json:"-"`

	Groups []Group `json:"groups,omitzero" model:"belongs_to_many"`
}

type Group struct {
	ID      int64  `json:"id"`
	OwnerID int64  `json:"ownerId"`
	Name    string `json:"name"`
	// timestamps...

	Owner   *User  `json:"owner,omitzero" model:"belongs_to,foreign_key=owner_id"`
	Members []User `json:"members,omitzero" model:"belongs_to_many"`
}
```

`Country` and `Prediction` are plain models; `Prediction` has a `Country` relationship (`belongs_to`) for the voting page. `Stage` is a string type with constants `StageSemi1`, `StageSemi2` and `StageFinal`, defined in `models/game_setting.go` and used by both `GameSetting` and `Country` (`models.md#enum-columns`).

JSON tags are camelCase because model structs go straight into Inertia props. Page-specific shapes (leaderboard rows, the voting list) are small structs in the handler package instead of models.

## Routes

All routes live in `routes/web.go`, in the `web` middleware group (sessions, CSRF, Inertia).

| Method | Path | Name | Middleware | Handler | Renders / does |
|---|---|---|---|---|---|
| GET | `/` | `home` | `auth.Authenticate` | inline | redirect to `voting.show` |
| GET | `/login` | `login` | `auth.RedirectIfAuthenticated` | `sessions.Create` | `Auth/Login` |
| POST | `/login` | | `auth.RedirectIfAuthenticated` | `sessions.Store` | log in, redirect to the intended page or `voting.show` |
| POST | `/logout` | `logout` | `auth.Authenticate` | `sessions.Destroy` | log out, redirect to `login` |
| GET | `/sign-up` | `sign-up` | `auth.RedirectIfAuthenticated` | `registrations.Create` | `Auth/SignUp` |
| POST | `/sign-up` | | `auth.RedirectIfAuthenticated`, `ThrottlePerHour(5)` | `registrations.Store` | create the user, log in, redirect to the intended page |
| GET | `/voting` | `voting.show` | `auth.Authenticate` | `voting.Show` | `Voting/Show` |
| PUT | `/countries/{country}/prediction` | `countries.prediction.update` | `auth.Authenticate` | `predictions.Update` | save a pick or a place, `web.Back()` |
| GET | `/groups` | `groups.index` | `auth.Authenticate` | `groups.Index` | `Groups/Index` |
| POST | `/groups` | `groups.store` | `auth.Authenticate` | `groups.Store` | create, redirect to `groups.show` |
| GET | `/groups/{group}` | `groups.show` | `auth.Authenticate` | `groups.Show` | `Groups/Show` |
| DELETE | `/groups/{group}` | `groups.destroy` | `auth.Authenticate` | `groups.Destroy` | delete, redirect to `groups.index` |
| GET | `/groups/{group}/join` | `groups.join` | `auth.Authenticate`, `middleware.ValidateSignature` | `memberships.Create` | `Groups/Join` |
| POST | `/groups/{group}/join` | | `auth.Authenticate`, `middleware.ValidateSignature` | `memberships.Store` | join, redirect to `groups.show` |
| GET | `/leaderboard` | `leaderboard.show` | `auth.Authenticate` | `leaderboard.Show` | `Leaderboard/Show`, `?group=<id>` filters |
| GET | `/up` | | (none, before middleware) | built in | health check |

Register the groups routes with `route.Resource("groups", routing.Resource{...})`. Register the prediction with `route.Prefix("/countries/{country}").Name("countries.").Singleton("prediction", routing.Singleton{Update: predictions.Update})` (`routing.md#singleton-resources`). Constrain `{group}` and `{country}` with `routing.Number`.

### Old endpoint to new route

| Old | New |
|---|---|
| `GET /api/auth/is-authenticated` | shared Inertia prop `auth.user` |
| `POST /api/auth/sign-up`, `/login`, `/logout` | `POST /sign-up`, `/login`, `/logout` |
| `GET /api/admin` | `game` prop of `Voting/Show` |
| `GET /api/country/:year` | `countries` prop of `Voting/Show` |
| `GET /api/score/` | `predictions` prop of `Voting/Show` |
| `PATCH /api/score/` | `PUT /countries/{country}/prediction` |
| `GET /api/group/` | `groups` prop of `Groups/Index` |
| `GET /api/group/?id=` | `GET /groups/{group}` |
| `POST /api/group/` | `POST /groups` |
| `DELETE /api/group/:id` | `DELETE /groups/{group}` |
| `POST /api/group/:id/generate-invite` | `inviteUrl` prop of `Groups/Show` (owner only) |
| `POST /api/group/join` | `POST /groups/{group}/join` (signed) |
| `GET /api/group/leaderboard` | `GET /leaderboard` |
| `PATCH /api/group/:id` | not ported |
| `POST/PATCH/DELETE /api/country/...`, `PATCH /api/admin` | console commands |
| `GET /api/health`, `/healthz`, `/readyz` | `GET /up` |

## Authentication

`authentication.md`, `hashing.md`, `rate-limiting.md`.

- **Middleware.** `m.Web.Append(auth.Session[models.User]{Username: "username"})` in `bootstrap/app.go`. Users log in with their username; there's no email.
- **Sign-up** (`registrations.Store`). Fields `username`, `password`, `password_confirmation`.
  - **Username rules:**
    - `rule.Required`, `rule.Min(3)`, `rule.Max(32)`;
    - an inline `rule.Func` that rejects non-printable characters (today's rule);
    - `model.Unique[models.User]().IgnoreCase()`.
  - **Whitespace.** The global `TrimStrings` middleware trims surrounding whitespace before validation, which replaces today's "no leading or trailing whitespace" check.
  - **Password rules:** `rule.Required`, `rule.Password`, `hash.Password`, `rule.Confirmed`, with `Password: rule.Password.Min(10)` set once in `bootstrap/app.go` (today's 10-byte minimum; 72 is enforced by `hash.Password`).
  - **On success:** `hash.Make`, `model.Create`, `auth.Login(r, &user, true)`, then `auth.RedirectIntendedRoute("voting.show")`.
- **Login** (`sessions.Store`). `auth.Attempt(r, form.Username, form.Password, true)`.
  - Throttle failed attempts per username and IP with `rate.Hit`, as in `authentication.md#throttling-login-attempts`: 5 per minute, cleared on success.
  - `Attempt` takes the same time for unknown users, as today.
  - The lookup is case-sensitive, as today. Making it case-insensitive later means a custom `auth.ModelUsers` (`authentication.md#finding-users-yourself`).
- **Logout** (`sessions.Destroy`). `auth.Logout`, then redirect to `login`.
- **Remember me** is always on (proposal 4), replacing today's 24-hour token cookie.
- **Sessions.** `SESSION_DRIVER=database`. The cookie is `HttpOnly`, `SameSite=Lax` and `Secure` over HTTPS by default.
- **CSRF.** The Inertia client sends the `XSRF-TOKEN` cookie back automatically (`csrf.md#javascript-and-inertia`).
- **Current user.** Pages read it from the shared prop `auth.user` (`{id, username}`), set in `share` with `models.CurrentUser(r)`.

## Authorization

Abilities live in `models/group.go` (`authorization.md`):

| Ability | Rule | Denied as |
|---|---|---|
| `ViewGroup(group)` | user is a member | `404` via `auth.DenyAsNotFound()`, so non-members can't probe group ids |
| `DeleteGroup(group)` | user is the owner | `403` |
| `InviteToGroup(group)` | user is the owner | the invite URL is not rendered |

Predictions need no policy: a user only ever writes their own row, keyed by the session's user id.

## Game rules

`models/game_setting.go` holds the rules that today live partly in the client:

- `CurrentGameSetting(ctx)` loads row 1.
- `(GameSetting) IsVotingOpen(now time.Time) bool` returns `is_voting_active && (voting_ends_at == nil || now.Before(*voting_ends_at))`. The deadline is enforced by the check itself, so no scheduled job is needed to close voting. Read `now` with `date.Now(r)` so tests can move the clock (`time.md`).
- `(GameSetting) IsFinalScored(now time.Time, finalists []Country) bool` returns true when the stage is `final`, voting is closed at `now` (`!IsVotingOpen(now)`, so a passed deadline closes it too), and every finalist has `final_points`. This fixes gap 11 in [Current system](01-current-system.md#known-bugs-and-gaps).

`predictions.Update` enforces, in this order (each failure is a validation error on the field unless noted):

1. Voting is open (a `"Voting is closed."` validation error on the stage's field otherwise, so the voting page keeps its place and rolls the vote back).
2. The country is in the settings' year (`404` otherwise).
3. **Semi stage:** the country's `stage` equals the current stage. Body `{pickedForFinal: bool}`. Picking a new country fails when the user already has 10 picks in this year and stage.
4. **Final stage:** the country `is_in_final`. Body `{finalPlace: int|null}`. `null` clears the place; otherwise it must be between 1 and the number of finalists, and not held by another of the user's predictions this year.
5. Upsert the row on `(user_id, country_id)` with `year` copied from the country. The upsert updates only the current stage's column (`picked_for_final` in a semi, `final_place` in the final), so placing a finalist keeps the semi pick that scores it.

Build the rules from the request (`validation.md#adding-rules-from-the-request`): the `Rules(r)` method loads the country and the settings and returns stage-specific rules.

## Scoring

`scoring/` is plain Go with no framework imports, so its unit tests need no database:

```go
package scoring

type Finalist struct {
	CountryID   int64
	FinalPoints int
	FinalOrder  int
}

type Pick struct {
	CountryID      int64
	PickedForFinal bool
	FinalPlace     *int
}

func Total(finalists []Finalist, picks []Pick, isFinalScored bool) int
```

- **Semi points:** 5 for each pick with `PickedForFinal` whose country is a finalist.
- **Final points** (only when `isFinalScored`):
  - rank finalists by `FinalPoints` descending, ties broken by `FinalOrder` ascending (proposal 6);
  - for each pick with a `FinalPlace`, d = |actual place − predicted place|:
    - d = 0 on the winner: 25
    - d = 0 elsewhere: 12
    - d = 1: 8
    - d = 2: 5
    - d = 3: 3
    - d = 4: 2
    - d = 5: 1
    - d > 5: 0
- **Ported tests:** today's `TestSortCountryList`, `TestCalculateSemiScore`, `TestCalculateFinalScore` and `TestCalculateTotalScore` cases move into `scoring/scoring_test.go`, adjusted to ids and the new tie rule.

`actions/leaderboard.go` builds the leaderboard for one user and an optional group id. It:
1. loads the user's groups (for the picker);
2. loads the members of those groups, or of the one group (a group the user isn't in is a `404`);
3. loads the finalists and the members' predictions for the settings' year in one query each;
4. scores each member with `scoring.Total`;
5. assigns dense-rank positions (equal points share a place) and sorts by position, then username.

## Group invites

- **Link.** `groups.Show` renders `inviteUrl` for the owner with `urls.TemporarySignedRoute(r, "groups.join", 7*24*time.Hour, "group", group.ID)` (`urls.md#signed-urls`).
- **Join page.** `GET /groups/{group}/join` runs `auth.Authenticate` first. A guest is sent to `login`, and the signed URL is stored as the intended URL, so login or sign-up returns there. `middleware.ValidateSignature` then answers `403` for a tampered (`"Invalid signature."`) or expired (`"This link has expired."`) link. The page shows the group's name and a Join button.
- **Join.** The button posts to the same signed URL, query string included. `memberships.Store` inserts into `group_user` with `InsertOrIgnore`, so joining twice is harmless. It then flashes "You've joined the group." and redirects to `groups.show`.
- **Revoking links.** Rotating `APP_KEY` invalidates outstanding links, as rotating `INVITE_SECRET` does today. It also logs everyone out, so it isn't a per-group revoke. Per-group revocation is not in scope.

`ValidateSignature` checks only the URL (`urls.Verify(r, r.URL)`, not the method), so the `POST` to the same signed URL passes. An expired link answers `403 "This link has expired."`; render that through the Inertia error page with a friendlier message. Cover both cases in feature tests.

## Administration

There's no admin UI today and none is planned (proposal 2). Admin work runs as console commands in the app container (`console.md`), through Coolify's terminal: `./app <command>`.

| Command | Does |
|---|---|
| `game:show` | Prints the settings row and the current stage's countries. |
| `game:settings [--year=2027] [--stage=semi1\|semi2\|final] [--voting=open\|closed] [--ends-at=<RFC 3339>\|--ends-in=30m\|--no-deadline]` | Updates the settings row. |
| `countries:list [--year=]` | Table of entries: stage, orders, finalist flag, final points. |
| `countries:update <code> [--year=] [--in-final=true\|false] [--final-order=N] [--final-points=N]` | Updates one entry after a show. |

New seasons' entries arrive as migrations (see [Phase 2](04-phase-2-backend.md#seed-data)), reviewed in a pull request like today. With no web admin there's no admin role; add `users.is_admin` and an `orAdmin` ability wrapper (`authorization.md#allowing-administrators-everything`) if an admin UI is ever built.

## Configuration

| Variable | Value in production | Notes |
|---|---|---|
| `APP_NAME` | `Vote For The Winners` | Page title, session cookie name |
| `APP_ENV` | `production` | |
| `APP_DEBUG` | `false` | |
| `APP_KEY` | generated with `./app key:generate --show` | Encrypts cookies, signs invite URLs. Secret. |
| `APP_URL` | `https://<domain>` | Production only answers this host (`middleware.md#trusting-hosts`). |
| `DATABASE_URL` | `postgres://...` | Secret. |
| `SERVER_HOST` / `SERVER_PORT` | `0.0.0.0` / `8000` | Set in the Dockerfile. |
| `SESSION_DRIVER` | `database` | |
| `CACHE_STORE` | `database` | Throttles share it. |
| `QUEUE_CONNECTION` | `database` | Unused for now. |
| `LOG_CHANNEL` | `stderr` | Coolify collects container logs. |
| `LOG_LEVEL` | `info` | Laravel Go logs each request at `debug` outside `local`, so `info` shows errors and command output but no request lines. Set `debug` for a while to see them. |
| `VITE_POSTHOG_KEY`, `VITE_POSTHOG_HOST` | optional | Build-time variables, as today. The Dockerfile copies them into the runtime image, where the Content Security Policy reads them. |
| `CSP_ENFORCE` | `false`, then `true` | `false` sends the policy as `Content-Security-Policy-Report-Only`; `true` enforces it ([Phase 4](06-phase-4-launch.md#security-headers)). |

Trusted proxies: Traefik is the only proxy in front of the container and the container publishes no port. So `m.Proxies = []string{"*"}` in `bootstrap/app.go` gives the visitor's real IP to the throttles (`middleware.md#trusting-proxies`). If a CDN is ever put in front, list the networks of both instead.
