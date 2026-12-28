# Architecture overview — Chốt Dashboard

Shape: **fullstack** (frontend + Go backend + PostgreSQL). Meetups, answers, orders, payments and accounts are stored, so all three parts are needed.

## 1. Stack

| Part | Choice | Notes |
|---|---|---|
| Frontend | Vite 6 + React 19 + TypeScript + Tailwind 4, ESLint, Vitest | The approved design (SB Admin 2 dashboard template) already in `code/frontend/`. Not scaffolded here; stories mount into it. No Next.js. |
| Backend | Go (module `github.com/ThanhNV121097/project-0a04c25e/backend`), `net/http` `ServeMux` with method+path patterns | One `main` package: `cmd/api`. Image builds `./cmd/api`. |
| Database | PostgreSQL 16, driver `pgx/v5` (`pgxpool`) | Hand-written parameterised SQL. |
| Run | `docker compose --profile local up` (postgres + backend + frontend) | Compose, Dockerfiles and `.github/workflows/` are committed and read-only to stories. |

## 2. Layout

```
code/backend/
  cmd/api/main.go            DATABASE_URL -> migrate -> listen $PORT; routes registered in handler()
  internal/apikit/           scaffold: request id, PathGuard, error envelope, Health, Decode   (keep)
  internal/upload/           scaffold: picture upload (WebP, 5 MB, sha256 name)                 (keep)
  internal/password/         scaffold: bcrypt cost 12 Hash/Check                                (keep)
  internal/ratelimit/        scaffold: per-address limiter for no-session writes                (keep)
  internal/bizclock/         scaffold: Vietnam clock — Now, Today, Day, At                      (keep)
  internal/migrate/          migration runner (this PR)
  internal/limits/           SignUp(), SignIn(), PublicWrite() — a fresh limiter per sessionless write route
  migrations/                <UTC timestamp>_<name>.up.sql / .down.sql + embed.go
  seed/                      added by the data story: the design's sample records as JSON
code/frontend/               the design; src/pages, src/components, src/lib, src/data (see §7)
docs/                        SRS, stories, test cases, architecture/{overview,erd,services}.md
```

Story code goes in `internal/<feature>/` packages (handlers + store per module: `members`, `meetups`, `responses`, `orders`, `billing`, `stats`), wired in `handler()`. No package imports a sibling feature's internals; shared helpers go in `internal/`.

## 3. Key decisions

| Decision | Choice | Rejected, and why |
|---|---|---|
| Sessions | Server-side session row in Postgres, random 32-byte id in an `httpOnly`, `SameSite=Lax` cookie, `Secure` only when the request came over https (local http must still sign in) | JWT: cannot be revoked on sign-out, and nothing here needs stateless auth. |
| Roles | `members.role` = `organizer` \| `admin`; sign-up always makes `organizer`; row scoping done in the handler from the session's member id | Separate roles table: two roles do not justify it. |
| Guests | Invite page `/join/:code` is open. A guest's answer gets a personal link (a secret token, stored hashed on the response) that alone may edit that response and its orders | Forcing sign-up: the brief says guests need no account. |
| Collections API | One generic handler for `/v1/<collection>` driven by a Go registry mirroring `schema.json`; column and sort names come only from the registry, values only as `$n` parameters | A handler per collection: eight copies of the same paging/filter code. GraphQL: the frontend contract (`useCollection`) is already REST. |
| Migrations | Own runner (`internal/migrate`): files applied in filename order, one transaction each, tracked in `schema_migrations`, advisory-locked | `golang-migrate`: pulls every database driver in and has no clean rule for `CREATE INDEX CONCURRENTLY`; ~120 lines cover the need. |
| Schema owner | The server applies migrations on boot, before it listens; `/healthz` answers 200 only after that and a database ping (503 `UNAVAILABLE` after 2 s without one) | A separate migrate job: the runtime creates an empty database and runs nothing else. |
| Money | `bigint` whole VND; the server prices orders from `menu_items` and ignores a client price | `numeric`/floats: VND has no minor unit. |
| Time | Slots stored as Vietnam local text `YYYY-MM-DDTHH:mm` (as in the design's data); instants sent with an offset (`+07:00`); "today" and "how far ahead" come from `bizclock` only | `time.Now()`: the server clock is UTC. |
| Transfer QR | Built by the billing story from the payer's bank BIN and account on the share the viewer owes; bank, account number and holder never appear as text fields to anyone but the owner and an Admin (AUTH-007) | Returning the bank fields to every viewer and building the QR in the browser: the account number would be readable in the API answer. |
| AFTER LAUNCH | Google Calendar event creation and inviting by email are drawn "Coming soon" (`<AfterLaunch>`) and not built; no key is asked for. "Add to my calendar" is a plain `.ics` download, needing no key. Reminders store only the channel choice (email or Zalo); nothing is sent | Wiring Google/Zalo/SMTP now: needs the owner's accounts. |
| Search | Accent- and case-insensitive `q=`: the data story uses the `unaccent` extension if the database role may create it (trusted in PG 13+), else a stored normalised column. It decides and records the choice in `erd.md` | — (a risk to settle at ERD time, not a default). |

## 4. Conventions

- **API**: paths in the contract are `/v1/...` with **no `/api` prefix** — the edge proxy strips it (the browser calls `/api/v1/...`). JSON field names are the design's (`schema.json`), snake_case. Lists answer `{"items","total","page","limit"}`.
- **Errors**: only `apikit.Fail`/`apikit.Write`; shape `{"error":{"code","message","details","request_id"}}`; bodies read with `apikit.Decode` (unknown field → 400 `UNKNOWN_FIELD`). Do not re-write the catalogue by hand.
- **Rate limits**: a write with no session gets its own `ratelimit.New(n, window)` — sign-up 10/hour, other public writes (responses, orders) 20/hour, sign-in 10/minute (the 11th answers 429). A route behind a session is never limited.
- **Passwords**: `password.Hash` / `password.Check` only. **Pictures**: `upload.FromEnv().FromRequest` only.
- **SQL**: parameterised; no `fmt.Sprintf` into SQL except identifiers taken from the registry. `golangci-lint` (`.golangci.yml`) runs in CI; a justified exception is `//nolint:<linter> // reason`.
- **Names**: Go packages lower-case singular words; tables snake_case plural, ids `text`; migrations `YYYYMMDDHHMMSS_<verb>_<thing>.up.sql` with a matching `.down.sql`. A migration with `CREATE INDEX CONCURRENTLY` holds only that statement (it runs outside a transaction).
- **Frontend**: pages `src/pages/PascalCase.tsx`, components `src/components/PascalCase.tsx`, API client `src/lib/<story-slug>.ts`, mock `src/lib/mock/<story-slug>.ts` (deleted when the API lands). Every visual value is a token from `src/theme.css` used through its Tailwind name; no raw colour, no arbitrary value, no CSS files (`theme.css`/`index.css` are not edited by stories). ESLint at error: `max-lines` 300, `complexity` 20, no unused vars, no `any`.
- **Tests**: Go tests beside the code; database tests read `TEST_DATABASE_URL` and skip without it. CI runs `go build`, `go vet`, `golangci-lint`, `go test -race`, `npm ci`, `npm run lint`, `npm run build`, `npm test`, and the token and security jobs.

## 5. Environment variables

Every service has a tracked `.env.example` (key names and comments, no secrets): `/.env.example`, `code/backend/.env.example`, `code/frontend/.env.example`.

| Key | Read by | Meaning |
|---|---|---|
| `DATABASE_URL` | backend | Postgres DSN; injected by compose and the runtime, never assembled from parts |
| `PORT` / `APP_PORT` | backend | Listen port: `PORT`, else `APP_PORT`, else 8080 |
| `UPLOAD_DIR`, `STORAGE_URL` | backend | Where pictures are written; the storage host that serves them (empty: `/api/v1/files/`) |
| `SEED_DEMO_PASSWORD` | backend seed | Demo password of every seeded member, ≥ 8 characters; the seed refuses to run without it (AUTH-003) |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | backend | Optional: create or update the Admin at start-up |
| `TEST_DATABASE_URL` | backend tests | Empty database for tests; they skip without it |
| `POSTGRES_USER/PASSWORD/DB`, `BACKEND_PORT`, `FRONTEND_PORT` | compose | Local database and published ports |
| `VITE_API_URL` | frontend build | API base; default `/api` |

## 6. Plan → modules → data

`docs/<module>/SRS.md` exists for `site`, `data`, `auth`, `meetups`, `survey`, `drinks`, `billing`, `habits`, `overview`. The design's eight collections (`banks, meetups, members, menu_items, orders, payments, responses, venues`) become one table each in the **Site data** story (DATA-001: text ids, `position`, `updated_at`, `source`). Stories after it add what the collections do not hold — at least a `sessions` table (auth) and any per-share rows billing needs — by new migrations; the `erd.md` / `services.md` are written per story in step 6 of the delivery flow, extending this document, never redesigning it. Habits and Overview figures are computed from these tables; nothing is stored twice.

## 7. Frontend facts (do not change in stories)

- `src/App.tsx` is the router; a story adds only an import and a `<Route>`. `src/theme.css`, `src/index.css`, `src/content.json`, `package.json`, `eslint.config.js`, `package-lock.json` belong to the scaffold.
- `src/data/index.ts` is the data layer (`useCollection`, `useRecord`, `saveRecord`, `deleteRecord`, `uploadPicture`); the Site-data story re-points it at the API (base `import.meta.env.VITE_API_URL ?? "/api"`, `credentials: "include"`) and deletes every JSON in `src/data/` except `schema.json`.
- Tokens: `theme.css` was read, not written. No token the design system names is known to be missing; a story blocked on one asks TL.
- The Dockerfile serves `dist/` with nginx on 3000. nginx does not proxy `/api`: in a deployment the edge routes `/api` to the backend (`deploy.yml`) and strips the prefix.

## 8. How to run

```
cp .env.example .env                       # once
docker compose --profile local up --build  # postgres, backend :8080, frontend :3000
curl localhost:8080/healthz                # {"status":"ok"} once migrations ran
```
Without Docker: `cd code/backend && DATABASE_URL=... go run ./cmd/api`, and `cd code/frontend && npm ci && npm run dev`. Checks: `go build ./... && go vet ./... && go test -race ./...` and `npm run lint && npm run build && npm test`.

## 9. Risks and open points

| Risk | Handling |
|---|---|
| `SEED_DEMO_PASSWORD`, `ADMIN_*` are not forwarded by the committed `docker-compose.yml` / `deploy.yml` | The project requests `SEED_DEMO_PASSWORD` as a secret so the runtime supplies it; without it the seed stops with an error by design (AUTH-003 AC-9). Compose is read-only here, so a local `docker compose up` signs nobody in until it is passed. |
| Under plain `docker compose up` the browser on :3000 has no `/api` proxy | Same-origin through the edge in deployment and the preview; a local run without it points `VITE_API_URL` at the backend and needs CORS, which is deliberately not enabled. |
| Public writes (responses, orders) with no session | Rate limited per address; prices, status and ids set by the server; a guest edits only through the personal-link token. |
| Seeded sample members share one demo password | Documented in `.env.example`; the owner clears them in `/admin/data` before launch (SRS auth §7). |
