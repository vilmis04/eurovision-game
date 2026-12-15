# Phase 3: frontend

> **Built as** one pull request (stacked on Phase 2), following the order of work below, with the old client (`eurovision-game-client` at `5f07f9b`) as the reference for look and behaviour. Every page was driven end to end in Chromium at 390×844 and 1280×800 against the development seeder (sign up, 10 picks in semi 1, stage switch to semi 2, placing finalists, results, leaderboard, invites in a second browser, error pages, logout). The old client wasn't run for side-by-side screenshots: it needs the retired API. Where the build differs from the plan below (the plan's text has been corrected where the build proved it wrong):
> - **Votes after voting closes.** Phase 2 answered them with `403 "Voting is closed."`, which made Inertia swap to the Error page and leave the `PUT` URL in the address bar. `predictions.Update` now returns a validation error on the stage's field (`pickedForFinal` or `finalPlace`), like every other rejected vote, so the page shows a toast and rolls the vote back. Docs 02 and 04 were updated, and the feature test now asserts the validation error.
> - **Votes show at once.** `router.put` uses Inertia's `optimistic` option; the response's partial `predictions` replaces the optimistic value, so a rejected vote is rolled back without a separate reload.
> - **Links in MUI.** MUI 5's `component` prop doesn't type-check with React 19's types for Inertia's `Link`, so the theme sets `MuiButtonBase`'s `LinkComponent` to a small `NavigationLink`: any MUI button with an `href` (bottom navigation, group rows, back arrow) navigates through Inertia. `theme.ts` is otherwise unchanged.
> - **Layouts.** `app.tsx` picks the default layout per page (`AuthLayout` for login, sign-up, join and for guests; `AppLayout` otherwise), and pages set only their gradient with Inertia's layout-props object (`VotingPage.layout = { gradient: Gradient.GRADIENT_2 }`). The toast lives in `AppLayout` (`ToastProvider`), fed by server flash through `router.on('flash')` and by the pages' own messages (rejected votes, copied invite link).
> - **Layout of `resources/js`.** No `types/shared.types.ts`: nothing reads typed shared props (the layout resolver validates `auth.user` itself). Added: `types/error.types.ts`, `features/auth` (form styles and header), `features/error/describeError.ts` (+ test), `components/MessageScreen` (join and error pages), `components/NavigationLink`. `MemberRow` is folded into `MemberList`. Styles stay in `*.styles.ts` files next to their components, as in the old client.
> - **Forms.** Submit buttons stay disabled until every `required` field has a value (the form's `checkValidity()`), as the old Formik forms did. Login shows the `username` error (wrong credentials, throttle) above the button, where the old client showed it; other fields show their errors underneath. Passwords aren't cleared after an error, as before.
> - **Error page.** Laravel Go has no `419`: a CSRF failure is a `403` that the framework renders before Inertia runs (see "Expired pages" in the bundled `inertia.md`), so there's no `419` branch. `403`s show the server's message, except the signed-URL middleware's two messages, which become "This invite link is invalid or has expired."
> - **Topbar.** When voting is closed (inactive or past the deadline) it says "Voting closed" and hides the timer; the old client kept counting down while an admin had closed voting, and said "Voting ended" only after the deadline. The `mm:ss` format still counts hours as minutes (`120:00`), as before.
> - **Join page.** A member opening an invite again sees "You're already in …" with a "Go to group" button.
> - **Fonts.** Poppins weights 300, 400, 500 and 700 (the ones the theme uses) from `@fontsource/poppins`; `modern-normalize` and the fonts are imported in `resources/css/app.css`. The page title is "Vote For The Winners" and the favicon is the old client's.
> - **Analytics.** Sends one page view at start and one per `navigate` event that changes the URL (polls and `replace` visits don't). Checked with a fake host: login, voting, groups and leaderboard each produced one `$pageview` (dropped by PostHog's bot filter in headless Chromium, as expected).
> - **Tooling.** `vp test` exists in Vite Plus 1.8 (Vitest 5.1); tests import from `vite-plus/test`. `npm test` runs it, and CI runs it in the frontend job. In test mode `vite.config.ts` leaves out `laravel-vite-plugin` (it refuses to start a dev server when `CI` is set) and the Inertia plugin, and declares the `@` alias itself. 25 tests: `orderCountries`, `calculateRemainingTime`, the intersection-observer threshold helpers and `describeError`.
> - `AGENTS.md` no longer calls the frontend Tailwind; the starter's `inertia-frontend` skill still mentions Tailwind and was left as shipped.

Goal: the client's pages, look and behaviour, rebuilt as Inertia pages fed by the Phase 2 handlers. The visual design (MUI theme, gradients, bottom navigation, drawers, flags) stays; the data layer is replaced.

Guides: `inertia.md`, `vite.md`, and the [Inertia v3 documentation](https://inertiajs.com/docs/v3) for client-side features (layouts, `router`, `<Form>`, `usePoll`).

## What changes in the client

| Today | With Inertia |
|---|---|
| `react-router-dom` routes in `App.tsx` | Laravel routes; `<Link>` and `router.visit` from `@inertiajs/react` |
| Redux store and Redux Toolkit Query APIs (`src/api/*`, `src/redux`) | Page props; `router.put/post/delete` and `<Form>` for writes |
| `<Auth>` wrapper and `is-authenticated` query | `auth.Authenticate` on the server; `usePage().props.auth.user` |
| `paths.ts` endpoint builders | A small `routes.ts` with page paths, or URLs passed as props |
| Formik + Yup | Inertia `<Form>`/`useForm`; validation errors come from the server |
| `ErrorOverlay` / `useErrorHandler` for API errors | Field errors from `errors`; the `Error` page for `4xx`/`5xx` (`ErrorPage: "Error"`) |
| Snackbar context fed by component effects | Server flash (`inertia.Flash(r, "toast", ...)`), read in the layout from `usePage().flash` |
| `pollingInterval` on queries | `usePoll` with `only` |
| `decodeInvite` and invite codes | Deleted; the signed URL is the invite |
| `VITE_BASE_URL` | Deleted; there's no separate API |
| nginx SPA fallback | Every page is a server route |

## Dependencies

- **Runtime:**
  - **Keep:** `@mui/material`, `@mui/icons-material`, `@emotion/react`, `@emotion/styled`, `dayjs`, `posthog-js`.
  - **Add:** `modern-normalize` (instead of the CDN stylesheet) and `@fontsource/poppins` (instead of Google Fonts, so the page loads no third-party CSS).
- **From the starter:** `react` and `react-dom` 19, `@inertiajs/react` 3, `typescript`, Vite Plus.
- **Drop:** `@reduxjs/toolkit`, `react-redux`, `react-router-dom`, `formik`, `yup`, `msw`, `jsdom` and the ESLint packages (see [Tooling](#tooling)).
- **MUI.** Stay on MUI 5 for the port: its latest 5.x (5.18) lists React 19 as a supported peer, so the move to React 19 needs no MUI rewrite. Moving to the current MUI major is a separate task after launch.

## Styling

The starter ships Tailwind (`@tailwindcss/vite`, `resources/css/app.css`). The game is styled entirely with MUI and Emotion. Remove Tailwind (proposal 1):
- the `tailwindcss()` plugin in `vite.config.ts`;
- the two packages;
- the `@import "tailwindcss"` CSS;
- the starter's `fonts.bunny.net` links in `resources/views/app.html`.

Keep `resources/css/app.css` for `modern-normalize` and the Poppins `@font-face` imports, or import both from `app.tsx`.

Move `theme.ts` to `resources/js/theme.ts` unchanged. Move `GlobalStyles` and `Background` with it.

## Layout of `resources/js`

```
app.tsx                       createInertiaApp; ThemeProvider, GlobalStyles; default layout; PostHog
theme.ts
analytics.ts
routes.ts                     page paths used by <Link> (voting, groups, leaderboard, login, sign-up)
types/
  shared.types.ts             SharedProps (auth.user, name), Flash
  game.types.ts               Stage, Game, Country, Prediction, Limits
  groups.types.ts             Group, Member
  leaderboard.types.ts        LeaderboardGroup, Player
layouts/
  AppLayout.tsx               background gradient, bottom navigation, toast
  AuthLayout.tsx              gradient only (login, sign-up, join)
components/                   Spinner, SubmitButton, TextFormField, Toast, icons, Background, GlobalStyles
features/
  voting/                     CountryRow, SemiVote, FinalVote, FinalVoteDrawer, OrderDrawer, Topbar,
                              orderCountries.ts, calculateRemainingTime.ts, useTimeLeft.ts (+ tests)
  groups/                     GroupRow, CreateGroupDialog, Navbar, ContextMenu, DeleteDialog,
                              MemberList, MemberRow, InviteButton, useIntersectionObserver (+ test)
  leaderboard/                FilterSelectDrawer, NoResults, PlayerRow
pages/
  Auth/Login.tsx, Auth/SignUp.tsx
  Voting/Show.tsx
  Groups/Index.tsx, Groups/Show.tsx, Groups/Join.tsx
  Leaderboard/Show.tsx
  Error.tsx
```

- **Page files.** `pages/` holds only page components: the root view loads `resources/js/pages/<Component>.tsx` for each response, so building blocks live in `features/` and `components/`.
- **Exports.** Pages use a default export, as Inertia's page resolution and the starter's `Welcome.tsx` expect. Everything else uses named exports.
- **Page names.** Each page function gets a searchable name (`VotingPage`, `GroupsPage`, `GroupPage`, `JoinGroupPage`, `LeaderboardPage`, `LoginPage`, `SignUpPage`).
- **Prop types.** They live in `types/*.types.ts` and mirror the props the Phase 2 feature tests assert. Keep enum conventions: keys in screaming snake case, values in snake case (`Stage.SEMI_1 = 'semi1'` keeps the server's value).
- **Layouts.** Assign them as Inertia persistent layouts, so the bottom navigation and background don't remount between pages. Each page that today calls `selectGradient` declares its gradient through the layout instead of a context.

## Pages

### Auth/Login and Auth/SignUp

- **Forms.** Inertia `<Form action="/login" method="post">` with `username` and `password`. Sign-up has `username`, `password` and `password_confirmation`; the old `repeatPassword` is renamed to match `rule.Confirmed`.
- **Errors.** Shown from `errors.<field>` under each field and in `SubmitButton`.
- **Hints.** The client keeps only conveniences: `required`, `maxLength={32}` and `autoComplete`. The server owns the rules, so the "8 vs 10 characters" mismatch disappears.
- **Invites.** The `?invite=` handling is gone: after login or sign-up the server redirects to the intended page, which is the invite.

### Voting/Show

- **Props.** `game`, `countries`, `predictions`, `limits`, `orderBy` (see Phase 2, slice 4). Build a `Map` of predictions by `countryId` once with `useMemo`, instead of today's `find` per row.
- **Semi pick.**
  ```tsx
  router.put(`/countries/${countryId}/prediction`, { pickedForFinal }, { preserveScroll: true, only: ['predictions'] })
  ```
  The "Top 10" toggle is disabled when `predictions` already holds `limits.semiPicks` picks, as today. The server enforces it too.
- **Final place.** `FinalVoteDrawer` lists places `1..limits.finalPlaces`, disables places used by other countries, and sends `{ finalPlace }`, with `null` to clear.
- **Errors.** A rejected vote (voting closed, deadline passed, limit reached, place taken) arrives as a validation error. Show it in the toast via the `onError` callback; the response's partial `predictions` already puts the UI back in line with the server.
- **Ordering.** `orderCountries` stays a pure function (ported with its test). The order drawer changes `?orderBy=` with `router.get(url, { orderBy }, { preserveState: true, preserveScroll: true, replace: true, only: ['orderBy'] })`.
- **Countdown.** `useTimeLeft` and `calculateRemainingTime` stay; the input is `game.votingEndsAt` (ISO string, UTC). When the countdown reaches zero, the page disables voting locally; the server already rejects late votes.
- **Polling.** `usePoll(15000, { only: ['game'] })`, as today's 15-second settings poll. When `game.stage` changes, reload `countries` and `predictions` too.
- **Flags.** `/flags/<code>.svg` from `public/flags` (moved from the client's `public/flags`).

### Groups/Index

- **Props.** `groups`; `GroupRow` links to `/groups/{id}`.
- **Create.** `CreateGroupDialog` posts with `<Form action="/groups" method="post">`; `errors.name` covers empty, too long and duplicate names. The character counter stays as a hint. On success the server redirects to the new group and flashes "Group created.", which replaces today's `?isNew=true`.
- **Polling.** `usePoll(60000)`, as today.

### Groups/Show

- **Props.** `group`, `members`, `isOwner`, `inviteUrl`. No invite request on mount: the URL is already in the props.
- **Owner actions.** "Copy invite link" copies `inviteUrl`; delete calls `router.delete(`/groups/${group.id}`)` after the confirmation dialog.
- **Context menu.** Logout posts to `/logout`.
- **Join toast.** "You've joined the group." arrives as flash, which replaces `?joined=true`.
- **Scroll effects.** The intersection-observer effects on the navbar title and member rows stay as they are.

### Groups/Join

- **Props.** `group`, `isMember`.
- **Join.** The button posts to the page's own URL, query string included (`usePage().url`), because the signature covers it.
- **Already a member.** Show a link to the group instead of the button.
- **Bad links.** Invalid or expired links never reach this page: the server answers `403` and the Error page explains "This invite link is invalid or has expired."

### Leaderboard/Show

- **Props.** `groups`, `selectedGroupId`, `players`, `hasResults`.
- **Group filter.** `FilterSelectDrawer` visits `/leaderboard?group=<id>` (or `/leaderboard` for all) with `preserveState`.
- **Display.** Positions 1 to 3 show the gold, silver and bronze stars; `NoResults` when `hasResults` is false.
- **Polling.** `usePoll(15000, { only: ['players', 'hasResults'] })`.

### Error

Replace the starter's `Error.tsx` with one in the game's style. Messages:
- `403` from the invite middleware: "This invite link is invalid or has expired."
- Other `403`s: the server's message (for example a member deleting someone else's group).
- `404`
- `500` and other server errors, with a Refresh button.

## Analytics

`analytics.ts` keeps lazy-loading PostHog when `import.meta.env.VITE_POSTHOG_KEY` is set. Inertia visits don't reload the page, so send page views from `router.on('navigate', ...)` with `capture_pageview: false` in `posthog.init`. Otherwise only the first page is counted.

## Tooling

- **Lint and format.** Adopt the starter's `npm run check` / `check:fix` (Vite Plus: oxlint and oxfmt, configured in `vite.config.ts`) instead of porting the client's ESLint 8 and Prettier 2 setup (proposal 10). The formatting changes from 2-space to the starter's 4-space, 120-column style.
- **Unit tests.** Vite Plus bundles Vitest. Run it with `vp test` (check `npx vp --help` in the installed version) and add `"test": "vp test"` to `package.json` and CI. Port these tests:
  - `Voting.utils.test.ts`, as tests of `orderCountries` and `calculateRemainingTime`;
  - the `useIntersectionObserver` test.

  `decodeInvite.test.ts`, `Auth.test.tsx` and `GroupJoin.test.tsx` test code that no longer exists; their behaviour is covered by the Phase 2 feature tests.
- **Types.** `npm run types:check` in CI.

## Order of work

1. Theme, fonts, normalize, `GlobalStyles`, `Background`, `AppLayout` and `AuthLayout`; remove Tailwind.
2. Login and sign-up; then every protected page shows behind them.
3. Voting page: the most complex, and the most used during the contest.
4. Groups list, group page, join page.
5. Leaderboard.
6. Error page, analytics, deleting the starter's welcome assets.

## Acceptance criteria

- Every page in [Client pages](01-current-system.md#client-pages) exists and matches today's look on a phone-sized screen. Compare screenshots of old and new at 390×844.
- No code from `src/api`, `src/redux`, `react-router-dom`, Formik or Yup remains.
- `npm run types:check`, `npm run check`, `vp test` and `npm run build` pass in CI.
- A full season can be played end to end on the temporary domain with the development seeder's data:
  - sign up, create a group, open the invite in another browser and join;
  - pick 10 in semi 1;
  - switch the stage with `game:settings`, pick in semi 2;
  - place the finalists;
  - enter results with `countries:update`, close voting;
  - see the leaderboard.
