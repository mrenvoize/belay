# Belay

Activity booking and instructor availability management for volunteer-led outdoor activity sites. Handles public enquiries, polls registered instructors for availability, and lets coordinators confirm bookings once sufficient instructor cover is in place.

The name comes from the climbing term for managing a safety rope — fitting the instructor oversight model at the heart of the system.

---

## Contents

- [Tech stack](#tech-stack)
- [Prerequisites](#prerequisites)
- [Project structure](#project-structure)
- [Development setup](#development-setup)
- [Running in development](#running-in-development)
- [Application URLs](#application-urls)
- [Running in production](#running-in-production)
- [Database migrations](#database-migrations)
- [Generating database code](#generating-database-code)
- [Running tests](#running-tests)
- [Configuration reference](#configuration-reference)

---

## Tech stack

| Layer | Choice |
|---|---|
| Backend | Go 1.24+ |
| HTTP router | chi v5 |
| Database | PostgreSQL 16+ |
| DB driver | pgx/v5 |
| Query generation | sqlc |
| Migrations | golang-migrate (embedded, run on startup) |
| Background jobs | River |
| Email | go-mail |
| Telegram | telegram-bot-api v5 |
| iCal | golang-ical |
| Frontend | Vue 3 + Vite + Vue Router + Pinia + Tailwind CSS |

---

## Prerequisites

**Development**

| Tool | Version | Install |
|---|---|---|
| Go | 1.24+ | https://go.dev/dl or `sudo dnf install golang` on Fedora |
| Node.js | 22+ | https://nodejs.org or via [fnm](https://github.com/Schniz/fnm) |
| Docker | any recent | https://docs.docker.com/get-docker |
| Docker Compose | v2 | included with Docker Desktop |
| sqlc | latest | see below |

**Installing sqlc**

sqlc is installed via `go install`, which places the binary in `$GOPATH/bin` (default `~/go/bin`).
That directory must be on your `PATH`:

```bash
# Install sqlc
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# Add ~/go/bin to PATH — add this line to your ~/.bashrc or ~/.zshrc
export PATH="$HOME/go/bin:$PATH"

# Reload your shell, then verify
sqlc version
```

**Production**

Docker and Docker Compose only.

---

## Project structure

```
belay/
├── cmd/server/main.go          # Server entrypoint
├── embed.go                    # Embeds sql/migrations into the binary
├── internal/
│   ├── config/                 # Env-based config loading
│   ├── db/                     # sqlc-generated query code (gitignored until generated)
│   ├── handlers/               # HTTP handlers (not yet implemented)
│   ├── notify/                 # Notifier interface + Email/Telegram implementations
│   ├── calendar/               # iCal feed writer
│   ├── jobs/                   # River background job workers
│   └── staffing/               # Staffability calculation (no HTTP/DB deps)
├── sql/
│   ├── migrations/             # golang-migrate SQL files (embedded in binary)
│   └── queries/                # sqlc query definitions
├── web/                        # Vue 3 + Vite frontend
├── docker-compose.yml
├── Dockerfile
├── sqlc.yaml
└── .env.example
```

---

## Development setup

### 1. Clone and configure

```bash
git clone https://github.com/martinrenvoize/belay
cd belay
cp .env.example .env
```

Edit `.env`. The minimum required change is `SESSION_SECRET` — the server refuses to start without it:

```bash
SESSION_SECRET=$(openssl rand -hex 32)
```

Add your email to `ADMIN_EMAILS` to gain admin access once the auth system is wired up.

### 2. Install Go dependencies

```bash
go mod download
```

### 3. Install frontend dependencies

```bash
cd web && npm install && cd ..
```

### 4. Generate database code

Run sqlc to generate the Go query wrappers from `sql/queries/`:

```bash
sqlc generate
```

This writes Go files to `internal/db/`. Re-run whenever you add or change a query in `sql/queries/`.

---

## Running in development

Start the database, backend, and frontend dev server separately so each can be restarted independently.

### Start the database

```bash
docker compose up db -d
```

PostgreSQL will be available on `localhost:5432`. Credentials are `belay/belay` as per `docker-compose.yml`.

### Start the backend

```bash
go run ./cmd/server
```

The server:
- Loads `.env` automatically
- Runs any outstanding migrations on startup
- Listens on the port set in `PORT` (default `8080`)

To proxy the frontend dev server instead of serving built assets, set `VITE_DEV_URL` in `.env`:

```
VITE_DEV_URL=http://localhost:5173
```

### Start the frontend dev server

```bash
cd web
npm run dev
```

Vite will start on `http://localhost:5173`. With `VITE_DEV_URL` set, the Go server proxies all non-API requests there, so you work against a single origin (`localhost:8080`) and get HMR.

### Typical dev workflow summary

```bash
# Terminal 1 — database
docker compose up db

# Terminal 2 — backend (add VITE_DEV_URL=http://localhost:5173 to .env)
go run ./cmd/server

# Terminal 3 — frontend
cd web && npm run dev
```

Navigate to `http://localhost:8080`.

---

## Application URLs

| URL | Description | Access |
|---|---|---|
| `/` | Public booking enquiry form | Anyone |
| `/login` | Magic-link login | Anyone |
| `/poll/:token` | Instructor availability poll response (linked from email) | Anyone with token |
| `/admin` | Admin dashboard | Admin |
| `/admin/enquiries` | Enquiry list | Admin |
| `/admin/enquiries/:id` | Enquiry detail | Admin |
| `/admin/instructors` | Instructor list | Admin |
| `/admin/instructors/new` | Add instructor | Admin |
| `/admin/activities` | Activity types | Admin |
| `/admin/sites` | Sites | Admin |
| `/instructor` | Instructor profile | Logged-in instructor |
| `/instructor/bookings` | Instructor's bookings | Logged-in instructor |

Admin access is granted to email addresses listed in `ADMIN_EMAILS`. Log in at `/login` to reach the admin or instructor areas.

---

## Running in production

Production uses Docker Compose. The `Dockerfile` performs a two-stage build: Node builds the Vue app, then Go compiles the server with the frontend assets and migration files embedded in the binary.

### 1. Configure

Create a `.env` file from the example and fill in all values:

```bash
cp .env.example .env
```

Required for production:

| Variable | Notes |
|---|---|
| `DATABASE_URL` | Update host from `localhost` to `db` when running inside Docker Compose |
| `SESSION_SECRET` | Generate with `openssl rand -hex 32`. Must not be the default. |
| `ADMIN_EMAILS` | Comma-separated list of admin email addresses |
| `BASE_URL` | Public URL, e.g. `https://belay.example.com` |
| `SMTP_*` | Required for magic link auth and booking notifications |

When running via Docker Compose, change the database host in `DATABASE_URL`:

```
DATABASE_URL=postgres://belay:belay@db:5432/belay?sslmode=disable
```

### 2. Build and start

```bash
docker compose up --build -d
```

This starts:
- `db` — PostgreSQL 16 with a persistent volume
- `app` — the compiled Go binary (migrations run automatically on startup)

### 3. View logs

```bash
docker compose logs -f app
docker compose logs -f db
```

### 4. Stop

```bash
docker compose down
```

To also remove the database volume (destructive — deletes all data):

```bash
docker compose down -v
```

### Deploying without Docker

Build the frontend and backend separately, then copy the binary to the server:

```bash
# Build frontend
cd web && npm ci && npm run build && cd ..

# Build backend (embeds web/dist and sql/migrations into the binary)
CGO_ENABLED=0 GOOS=linux go build -o belay ./cmd/server
```

Copy `belay` and `.env` to the server. The binary is self-contained — no separate asset directory is needed. Run it with a process supervisor (systemd, supervisord, etc.) pointing at your PostgreSQL instance.

---

## Database migrations

Migrations live in `sql/migrations/` and are embedded into the binary at compile time. They run automatically when the server starts. There is no separate migration command.

Files follow the golang-migrate naming convention:

```
sql/migrations/
├── 000001_initial.up.sql
└── 000001_initial.down.sql
```

To add a migration, create the next numbered pair:

```
000002_add_something.up.sql
000002_add_something.down.sql
```

The `up` file is applied automatically on next server start. The `down` file is not run automatically — it exists for manual rollback if needed.

---

## Generating database code

[sqlc](https://sqlc.dev) generates type-safe Go from the SQL query files in `sql/queries/`. The configuration is in `sqlc.yaml`.

```bash
# Generate (or regenerate) internal/db/
sqlc generate

# Verify queries compile against the schema without generating
sqlc vet
```

Add new queries to the appropriate file in `sql/queries/`, then re-run `sqlc generate`. Never write raw query strings in handler code — all DB access goes through the generated `internal/db` package.

---

## Running tests

```bash
# All tests
go test ./...

# Staffing package only (no DB or network needed)
go test ./internal/staffing/...

# With race detector
go test -race ./...

# Verbose
go test -v ./internal/staffing/...
```

The staffability calculation in `internal/staffing` is fully unit-testable with no external dependencies. Everything else that requires a database will need an integration test setup (not yet wired up).

---

## Configuration reference

All configuration is via environment variables. Copy `.env.example` to `.env` for local development.

| Variable | Default | Required | Description |
|---|---|---|---|
| `DATABASE_URL` | `postgres://belay:belay@localhost:5432/belay?sslmode=disable` | Yes | PostgreSQL connection string |
| `PORT` | `8080` | No | HTTP listen port |
| `BASE_URL` | `http://localhost:8080` | Yes | Public URL (used in email links) |
| `ADMIN_EMAILS` | — | Yes | Comma-separated admin email addresses |
| `SESSION_SECRET` | — | **Yes** | Secret key for session tokens. Server will not start without this. |
| `SMTP_HOST` | — | For email | SMTP server hostname |
| `SMTP_PORT` | `587` | No | SMTP port |
| `SMTP_USER` | — | For email | SMTP username |
| `SMTP_PASS` | — | For email | SMTP password |
| `SMTP_FROM` | `belay@example.com` | For email | Sender address |
| `TELEGRAM_BOT_TOKEN` | — | For Telegram | Bot token from @BotFather |
| `VITE_DEV_URL` | — | Dev only | If set, proxies frontend requests to this URL (e.g. `http://localhost:5173`) |
