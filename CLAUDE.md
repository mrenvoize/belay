# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

Belay is an activity booking and instructor availability management system for volunteer-led outdoor sites. Groups submit enquiries; Belay canvasses instructors via magic-link email polls, detects when all activity slots are staffed, and lets a coordinator confirm the booking.

## Development commands

### Running in development (three terminals)

```bash
# Terminal 1 — database
docker compose up db

# Terminal 2 — backend (set VITE_DEV_URL=http://localhost:5173 in .env)
go run ./cmd/server

# Terminal 3 — frontend with HMR
cd web && npm run dev
```

Navigate to `http://localhost:8080`. With `VITE_DEV_URL` set, Go proxies all non-`/api` requests to the Vite dev server, so you get a single origin.

### Tests

```bash
go test ./...                    # all tests
go test ./internal/staffing/...  # staffing package only (no DB or network)
go test -race ./...              # with race detector
```

### Database code generation

After editing `sql/queries/*.sql` or `sql/migrations/`, regenerate the DB layer:

```bash
sqlc generate   # regenerates internal/db/ — never edit that package by hand
sqlc vet        # validate without generating
```

### Production build

```bash
cd web && npm ci && npm run build && cd ..
CGO_ENABLED=0 GOOS=linux go build -o belay ./cmd/server
```

The binary embeds `web/dist` and `sql/migrations` and is fully self-contained.

## Architecture

### Request path

`cmd/server/main.go` wires everything: loads config, connects to Postgres via `pgxpool`, runs migrations, mounts `handlers.NewRouter` at `/api`, starts background goroutines, and serves the embedded Vue app (or proxies to Vite in dev).

### Backend packages

| Package | Responsibility |
|---|---|
| `internal/config` | Env-based config loading |
| `internal/db` | sqlc-generated queries — **do not edit by hand** |
| `internal/handlers` | All HTTP handlers, middleware, background jobs |
| `internal/notify` | `Notifier` interface + `Dispatcher` (email/Telegram with fallback) |
| `internal/staffing` | Pure-Go staffability logic — no HTTP or DB deps |
| `internal/calendar` | iCal feed writer |

The `Handler` struct in `internal/handlers` holds `q *db.Queries`, `cfg *config.Config`, and `notifier *notify.Dispatcher`. All handlers are methods on this struct.

### Authentication

Magic-link only — no passwords. Admins are email addresses in `ADMIN_EMAILS`. Instructors are rows in `instructors`. A single email can be both. Sessions live in the `sessions` table (signed cookie). Middleware: `RequireSession`, `RequireAdmin`, `RequireInstructor`.

### Notifications

`notify.Dispatcher` routes to email or Telegram based on instructor preference, with automatic email fallback. The `instrContact` helper in handlers picks the right channel/ID pair before calling `dispatcher.Send`.

### Staffability

`internal/staffing.IsEnquiryCovered` (and `IsSlotCovered`) are pure functions with no side effects. After each poll response, `tryTransitionToStaffable` calls them to decide whether to advance the enquiry status. This package has comprehensive table-driven tests.

### Background jobs

`StartBackgroundJobs` in `internal/handlers` launches three goroutines (poll expiry every 15 min, reminder emails every hour, Telegram long-poll bot). All respect context cancellation. The `internal/jobs` River stubs are unused scaffolding.

### Database migrations

Files in `sql/migrations/` follow golang-migrate naming (`000001_initial.up.sql` / `000001_initial.down.sql`). They are embedded at compile time and run automatically on startup. Down files exist for manual rollback only — they are never run automatically.

To add a migration:
```bash
touch sql/migrations/000006_add_something.up.sql
touch sql/migrations/000006_add_something.down.sql
# Then update sql/queries/ and run: sqlc generate
```

### Frontend

Vue 3 + Vite + Vue Router + Pinia + Tailwind CSS v4. All API calls go through `web/src/api/client.js` (Axios instance with `/api` prefix). Auth state lives in `web/src/stores/auth.js`. Navigation guards enforce `requiresAdmin` / `requiresInstructor` meta flags using a single `fetchMe` call on first navigation.

### Multi-tenancy

The schema has `organisation_id` FKs throughout, but the code currently assumes a single org resolved via `GetFirstOrganisation`. Multi-tenancy scaffolding is in place if needed later.
