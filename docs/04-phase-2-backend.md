# Phase 2: backend

> **Built as** one pull request (stacked on Phase 1) rather than eight, with every slice below and its tests. Feature tests cover each page's Inertia component and props, every rule, and every item in [Known bugs and gaps](01-current-system.md#known-bugs-and-gaps) that the port fixes. The pages are placeholder components until Phase 3. The ten proposals in the [docs README](README.md) were accepted as written. The open questions keep their default behaviour.
>
> Where the build differs from the plan below (the plan's text has been corrected where the framework proved it wrong):
> - `IsFinalScored(now, finalists)` takes the time, because "voting is closed" includes a passed deadline.
> - `voting_ends_at` and the other timestamps are `timestamp without time zone`, which is what the schema builder's `Timestamp` makes. The app stores UTC.
> - The prediction upsert updates only the current stage's column, so placing a finalist keeps its semi pick.
> - `groups.Destroy` checks `ViewGroup` first, so a non-member gets `404` and another member gets `403`.
> - `Groups/Show` sends `isOwner` and `inviteUrl` together; `inviteUrl` is `null` for everyone but the owner.
> - The group-name uniqueness rule is `model.Unique[models.Group]().Where("owner_id", user.ID)`.
> - The `Group` factory attaches its owner as the first member, as the app does.
> - The development seeder also sets the settings row to 2026, semi 1, with voting open, so the seeded game is playable.
> - The starter's example broadcast channel (`routes/channels.go`, which authorized everyone) was removed with the other examples. The starter's `/storage` routes and the `status` shared prop stay.
> - Laravel Go v0.3.0 has no `migrate:rollback`. Migrations only run forward, so a bad migration is fixed with a new one.
> - The framework's `authentication.md` (login throttling example) shows `_, _ = rate.Hit(...)`, but `rate.Hit` returns only an `error`; `rate-limiting.md` has it right.

Goal: every rule from [Current system](01-current-system.md) implemented in Go, with the server-side fixes from [Target architecture](02-target-architecture.md), covered by tests. Pages may render placeholder components until Phase 3; feature tests assert Inertia components and props, so the backend can be finished and verified first.

Work in vertical slices, one pull request each, in this order. Each slice keeps CI green and deploys to the temporary domain.

| # | Slice | Depends on |
|---|---|---|
| 1 | Schema, models, factories | Phase 1 |
| 2 | Authentication | 1 |
| 3 | Game settings, countries, admin commands | 1 |
| 4 | Voting page and predictions | 2, 3 |
| 5 | Scoring | 3 |
| 6 | Groups and invites | 2 |
| 7 | Leaderboard | 5, 6 |
| 8 | Seed data and cleanup | all |

Before writing framework code in a slice, read the bundled guide for it (`.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` prints the docs directory). The guide names in this document refer to that directory.

## 1. Schema, models, factories

Guides: `migrations.md`, `schema.md`, `models.md`, `model-relationships.md`, `factories.md`.

1. **Users migration.** Replace the starter's users migration (`0001_01_01_000000_create_users_table.go`) with the username-based table from [Schema](02-target-architecture.md#schema). Editing it is fine here: it has never run in production. Remove `email_verified_at` and the starter's email-based `User` fields.
2. **Game tables.** Generate migrations with `laravel make:migration` (or `go run . make:migration`), one table per migration:
   - `create_game_settings_table`: includes `table.Check("game_settings_single_row", "id = 1")`.
   - `create_countries_table`.
   - `create_predictions_table`: ends with `db.Exec(ctx, "CREATE UNIQUE INDEX predictions_user_year_place_unique ON predictions (user_id, year, final_place) WHERE final_place IS NOT NULL")`.
   - `create_groups_table`.
   - `create_group_user_table`.
   - `insert_game_settings_row`: see [Seed data](#seed-data).
3. **Users index.** Add `CREATE UNIQUE INDEX users_username_lower_unique ON users (lower(username))` to the users migration with `db.Exec`.
4. **Models.** `User`, `GameSetting` and `Stage`, `Country`, `Prediction`, `Group`, with the relationships in [Models and relationships](02-target-architecture.md#models-and-relationships). Keep the starter's `auth.Authenticatable` methods on `User`.
5. **Factories** in `database/factories/`:
   - `User`: username from the faker, password `password`.
   - `Country`: year 2026, stage `semi1`.
   - `Prediction`: `For("user", User)` and `For("country", Country)`.
   - `Group`: `For("owner", User)`.
   - States for a finalist country and a final-stage settings row.

**Tests** (`tests/feature/schema_test.go`):
- A fresh database migrates. `RefreshDatabase` already proves this on every run.
- Two users whose names differ only in case can't both be inserted (unique index).
- Two predictions of one user can't share a `final_place` in a year, but any number may have none.
- A second `game_settings` row is refused.

## 2. Authentication

Guides: `authentication.md`, `validation.md`, `hashing.md`, `rate-limiting.md`, `inertia.md#shared-data`.

1. **Session middleware.** In `bootstrap/app.go`, use `auth.Session[models.User]{Username: "username"}`. Set `Password: rule.Password.Min(10)` on the options and `m.Proxies = []string{"*"}`.
2. **Shared props.** `share` returns `"auth.user"` as `{id, username}` (or `nil`), plus the app name. Wrap the user in a small struct, so new `User` fields don't leak to every page by accident.
3. **Handlers:**
   - `handlers/sessions`: `Create` renders `Auth/Login`; `Store` validates and throttles, then `auth.Attempt(..., true)` and `auth.RedirectIntendedRoute("voting.show")`; `Destroy` calls `auth.Logout` and redirects to `login`.
   - `handlers/registrations`: `Create` renders `Auth/SignUp`; `Store` validates, hashes, creates, `auth.Login(r, &user, true)` and redirects to the intended page.
4. **Routes.** Register them as in [Routes](02-target-architecture.md#routes). `/` redirects to `voting.show`. Name `/login` `login`, because `Authenticate` redirects guests to that name.
5. **Throttles.**
   - `POST /sign-up` gets `middleware.ThrottlePerHour(5).WithBucket("sign-up")`.
   - Login failures use `rate.Hit` on a key built from the lowercased username and `r.IP()`, 5 per minute, as in `authentication.md#throttling-login-attempts`. The error goes on the `username` field.

**Tests** (`tests/feature/auth_test.go`):
- **Guests:** a guest visiting `/voting` is redirected to `/login`; `/up` answers `200` without a session.
- **Sign-up:**
  - creates the user, logs them in and redirects to `/voting`;
  - the password is stored hashed, never in plain text;
  - rejects a username shorter than 3 or longer than 32 characters;
  - rejects a username with control characters;
  - rejects a username taken in another case (`Anna` vs `anna`);
  - rejects a password under 10 characters, over 72 bytes, or not confirmed;
  - stores surrounding whitespace trimmed.
- **Login:**
  - with the right password, logs in and returns to the intended page;
  - with a wrong password or unknown user, stays a guest with an error on `username`;
  - the sixth failure in a minute is throttled; a success clears the counter.
- **Logout:** logs out and redirects to `/login`.
- **Guest-only pages:** a logged-in user visiting `/login` or `/sign-up` is redirected away.
- **Props:** `auth.user` holds `id` and `username` and nothing else (`AssertPropMissing("auth.user.password")`).

## 3. Game settings, countries, admin commands

Guides: `models.md`, `console.md`, `time.md`.

1. **`models/game_setting.go`.** Holds `CurrentGameSetting(ctx)`, `IsVotingOpen(now)` and `IsFinalScored(now, finalists)`, as described in [Game rules](02-target-architecture.md#game-rules).
2. **Country queries** used by more than one handler or action, as functions in `models/country.go`:
   - `CountriesForStage(ctx, year, stage)`. For a semi, that semi's countries ordered by `semi_order`. For the final, `is_in_final` countries ordered by `final_order`, then name for countries without an order yet.
   - `Finalists(ctx, year)`.
3. **Commands** from [Administration](02-target-architecture.md#administration), registered in `commands/commands.go`:
   - `game:show`
   - `game:settings`
   - `countries:list`
   - `countries:update`

   They validate their options: stage values, RFC 3339 times, positive orders and points. They print the resulting row, so a typo is visible immediately.

**Tests:**
- `IsVotingOpen` (plain unit test, no database): active with no deadline is open; active before the deadline is open; active after it is closed; inactive is closed.
- `IsFinalScored`: false during semis, false while final voting is open, false while any finalist lacks `final_points`, otherwise true.
- `CountriesForStage` returns the right countries in the right order for each stage.
- **Commands** (`tests/feature/commands_test.go`, `client.CommandArgs(...)` from `testing.md#testing-console-commands`):
  - `game:settings --stage=final --voting=open --ends-in=30m` updates the row with the clock's time plus 30 minutes;
  - an invalid stage exits non-zero and changes nothing;
  - `countries:update se --in-final=true --final-order=3` updates the entry;
  - an unknown code fails.

## 4. Voting page and predictions

Guides: `inertia.md`, `validation.md#adding-rules-from-the-request`, `models.md#upserts`.

1. **`handlers/voting.Show`** renders `Voting/Show` with:
   - `game`: `{year, stage, isVotingOpen, votingEndsAt}` (`isVotingOpen` computed with `date.Now(r)`).
   - `countries`: `[{id, name, code, artist, song, semiOrder, finalOrder}]` for the current stage.
   - `predictions`: `[{countryId, pickedForFinal, finalPlace}]` of the current user for these countries. There's no "ensure rows exist" step; a missing prediction means "not picked".
   - `limits`: `{semiPicks: 10, finalPlaces: <number of finalists>}`, so the client doesn't hard-code them.
   - `orderBy`: the validated `?orderBy=` value (`performance`, `voting` or `alphabetical`; default `performance`).
2. **`handlers/predictions.Update`** for `PUT /countries/{country}/prediction`. Form `UpdatePrediction{PickedForFinal *bool; FinalPlace *int}` with `Rules(r)` that:
   - loads the country (`model.FromRoute`) and the settings;
   - returns a `"Voting is closed."` validation error on `pickedForFinal` (semis) or `finalPlace` (final) when voting isn't open (changed from `403` in Phase 3, see its "Built as" note);
   - returns `404` for a country outside the settings' year;
   - applies the stage's rules from [Game rules](02-target-architecture.md#game-rules). The 10-pick limit and the "place taken" check are `rule.Func` rules that query the user's other predictions.

   The handler upserts on `(user_id, country_id)` (`model.Upsert` updating only the stage's column: `picked_for_final` in a semi, `final_place` in the final) and returns `web.Back()`. A unique-violation from the partial index (a race between two tabs) is mapped to the same "place taken" validation error.

**Tests** (`tests/feature/predictions_test.go`, using `client.Travel` and `client.TravelTo` from `testing.md#time-travel`):

- **Page:** shows only the current semi's countries in running order, with the user's own predictions and nobody else's.
- **Semi picks:**
  - a pick is saved, and unpicking it saves `false`;
  - an 11th pick in the same semi is rejected; the 10 picks of semi 1 don't count against semi 2;
  - a pick for a country of another semi is rejected;
  - a pick for a country of another year is a `404`.
- **Voting window:**
  - with voting inactive, every update fails validation with "Voting is closed.";
  - with `voting_ends_at` in the past, every update fails the same way, even while `is_voting_active` is true.
- **Final places:**
  - a place is saved, and `null` clears it;
  - a place on a non-finalist is rejected;
  - place 0 or a place above the number of finalists is rejected;
  - a place held by another of the user's countries is rejected; the same place held by another user is fine.
- **Upsert:** saving twice updates one row instead of creating two.

## 5. Scoring

`scoring/scoring.go` and `scoring/scoring_test.go`, plain Go (see [Scoring](02-target-architecture.md#scoring)).

Port the cases from the service's `score/service_test.go` (`TestSortCountryList`, `TestCalculateSemiScore`, `TestCalculateFinalScore`, `TestCalculateTotalScore`), then add:

- Ties in `FinalPoints` are ranked by `FinalOrder`.
- The winner placed first earns 25, any other exact place 12, and distances 1 to 5 earn 8, 5, 3, 2, 1. Distance 6 earns 0.
- A pick without a place earns nothing in the final.
- With `isFinalScored` false, only semi points count.
- A "Top 10" pick on a country that didn't qualify earns nothing.

Write the scoring tests table-driven, one row per rule, so the scoring rules can be read off the table.

## 6. Groups and invites

Guides: `routing.md#resource-routes`, `authorization.md`, `urls.md#signed-urls`, `model-relationships.md#attaching-and-syncing-join-rows`, `inertia.md#flash-data`.

1. **Abilities.** `ViewGroup`, `DeleteGroup` and `InviteToGroup` in `models/group.go`. `ViewGroup` denies with `auth.DenyAsNotFound()` (a `404`).
2. **`handlers/groups`:**
   - **`Index`** renders `Groups/Index` with `groups: [{id, name, memberCount, members: [username]}]`, ordered by name, members eager-loaded.
   - **`Store`** validates the name: `rule.Required`, `rule.Max(20)`, and `model.Unique[models.Group]().Where("owner_id", user.ID)` (`validation.md#filtering-rows`). In one `db.Transaction` it creates the group and attaches the owner as a member. It flashes `toast: "Group created."` and redirects to `groups.show`.
   - **`Show`** authorizes `ViewGroup` and renders `Groups/Show` with:
     - `group: {id, name}`;
     - `members: [username]`;
     - `isOwner`;
     - `inviteUrl` (owner only, `urls.TemporarySignedRoute(r, "groups.join", 7*24*time.Hour, "group", group.ID)`).
   - **`Destroy`** authorizes `ViewGroup` (`404` for non-members), then `DeleteGroup` (`403` for other members), deletes the group, flashes `toast: "Group "<name>" deleted."` and redirects to `groups.index`.
3. **`handlers/memberships`:**
   - **`Create`** renders `Groups/Join` with `group: {id, name}` and `isMember`.
   - **`Store`** runs `db.Table("group_user").InsertOrIgnore(...)`, flashes `toast: "You've joined the group."` and redirects to `groups.show`.

**Tests** (`tests/feature/groups_test.go`):
- **Index:** lists only the user's groups, with member names.
- **Create:**
  - makes the user owner and first member;
  - rejects an empty name or one over 20 characters;
  - rejects a duplicate name for the same owner, while a different owner may use the same name.
- **Show:** works for a member; a non-member gets a `404`.
- **Delete:** the owner can delete; a member gets a `403` and the group still exists.
- **Invite link:** only the owner's page has `inviteUrl`.
- **Joining:**
  - a valid invite shows the join page and joining adds the user, once even when repeated;
  - a tampered signature is a `403`; an invite past 7 days is a `403` (time travel);
  - a guest opening an invite is sent to `/login`, and after logging in lands back on the join page.

## 7. Leaderboard

1. **`actions/leaderboard.go`** builds the rows as described in [Scoring](02-target-architecture.md#scoring). Load members and predictions with one query each, never one per member.
2. **`handlers/leaderboard.Show`** validates `?group=` (optional integer) and renders `Leaderboard/Show` with:
   - `groups: [{id, name}]`;
   - `selectedGroupId` (or `null` for all);
   - `players: [{username, points, position}]`;
   - `hasResults` (any player above 0, which replaces the client's check).

**Tests** (`tests/feature/leaderboard_test.go`):
- Players are the distinct members of all the user's groups; a member of two groups appears once.
- `?group=` limits the list to one group; a group the user isn't in is a `404`.
- Positions are dense: 30, 30, 20 rank 1, 1, 2.
- During semis only semi points count; after the final closes with results entered, final points are added.
- A user in no groups sees an empty list and `hasResults: false`.

## Seed data

Production runs migrations only (proposal 9), so rows the app needs to start belong in migrations (`seeding.md`).

- **Settings row.** Migration `insert_game_settings_row`: `{id: 1, year: 2027, stage: semi1, is_voting_active: false, voting_ends_at: null}`. Use `InsertOrIgnore` so it never overwrites a live row.
- **Each season's entries.** One migration per year when they are announced, for example `insert_countries_2027`, with `InsertOrIgnore` on `(year, name)`:
  - semi countries with `semi_order`;
  - automatic finalists with `stage: final, is_in_final: true`.

  The old repository's README rules still apply: never edit a merged migration; keep schema and data in separate migrations.
- **Development seeder.** `database/seeders/development.go` loads the 2026 entries, copied from the old `0006_seed_countries_2026.sql` (15 in semi 1, 14 in semi 2, 5 automatic finalists). It also creates a few users, two groups and some predictions, so `laravel migrate:fresh --seed` gives a playable local game. Seeders never run in production unless forced.

## 8. Cleanup

- Remove the welcome page, its handler, test and artwork, and `routes/api.go`'s version route.
- Remove the starter's example event and listener if nothing uses them, and its example broadcast channel (which authorized every user).
- `go vet ./...` and `go test ./...` are green; `laravel route:list` matches the table in [Routes](02-target-architecture.md#routes).

## Acceptance criteria

- Every endpoint and rule in [Current system](01-current-system.md) has a route, command or test here, apart from the not-ported `PATCH /api/group/:id`.
- Every item in [Known bugs and gaps](01-current-system.md#known-bugs-and-gaps) has a test that fails on the old behaviour.
- Feature tests assert each page's Inertia component and props, so Phase 3 can build pages against known props.
