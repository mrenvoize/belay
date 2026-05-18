# Belay — Project Specification

## Overview

Belay is an activity booking and instructor availability management system for
volunteer-led outdoor activity sites. It handles enquiries from scout groups and
the public, polls registered instructors for availability, and allows coordinators
to confirm bookings once sufficient instructor cover is established.

The name comes from the climbing term for managing a safety rope — fitting the
instructor oversight model at the heart of the system.

---

## Tech Stack

| Layer | Choice |
|---|---|
| Backend language | Go (latest stable) |
| HTTP router | `github.com/go-chi/chi/v5` |
| Database | PostgreSQL 16+ |
| DB driver | `github.com/jackc/pgx/v5` |
| Query generation | `github.com/sqlc-dev/sqlc` |
| Migrations | `github.com/golang-migrate/migrate/v4` |
| Background jobs | `github.com/riverqueue/river` |
| Email | `github.com/wneessen/go-mail` |
| Telegram | `github.com/go-telegram-bot-api/telegram-bot-api/v5` |
| iCal generation | `github.com/arran4/golang-ical` |
| Config | `github.com/joho/godotenv` + environment variables |
| Frontend | Vue 3 + Vite + Vue Router + Pinia + Tailwind CSS |
| API client | Axios |

Go module name: `github.com/YOUR_USERNAME/belay`

---

## Project Structure

```
belay/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── db/
│   │   └── (sqlc generated files)
│   ├── handlers/
│   │   ├── admin.go
│   │   ├── auth.go
│   │   ├── enquiry.go
│   │   ├── instructor.go
│   │   └── poll.go
│   ├── notify/
│   │   ├── notifier.go      (interface definition)
│   │   ├── email.go
│   │   └── telegram.go
│   ├── calendar/
│   │   └── ical.go
│   ├── jobs/
│   │   └── jobs.go
│   └── staffing/
│       └── staffing.go      (staffability calculation logic)
├── sql/
│   ├── migrations/
│   │   └── 001_initial.sql
│   └── queries/
│       ├── enquiries.sql
│       ├── instructors.sql
│       ├── activities.sql
│       ├── polls.sql
│       ├── bookings.sql
│       └── auth.sql
├── web/
│   ├── src/
│   │   ├── views/
│   │   │   ├── public/
│   │   │   │   ├── EnquiryForm.vue
│   │   │   │   └── PollResponse.vue
│   │   │   ├── admin/
│   │   │   │   ├── Dashboard.vue
│   │   │   │   ├── EnquiryList.vue
│   │   │   │   ├── EnquiryDetail.vue
│   │   │   │   ├── InstructorList.vue
│   │   │   │   ├── InstructorForm.vue
│   │   │   │   ├── ActivityList.vue
│   │   │   │   └── SiteList.vue
│   │   │   └── instructor/
│   │   │       ├── Profile.vue
│   │   │       └── MyBookings.vue
│   │   ├── components/
│   │   ├── router/
│   │   │   └── index.js
│   │   ├── stores/
│   │   │   └── auth.js
│   │   └── main.js
│   ├── package.json
│   └── vite.config.js
├── sqlc.yaml
├── docker-compose.yml
├── Dockerfile
├── .env.example
├── go.mod
└── go.sum
```

---

## Database Schema

Run as a single migration: `sql/migrations/001_initial.sql`

```sql
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Multi-tenancy anchor (single row for now, ready for expansion)
CREATE TABLE organisations (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL,
    slug        TEXT NOT NULL UNIQUE,
    timezone    TEXT NOT NULL DEFAULT 'Europe/London',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Physical locations where activities take place
CREATE TABLE sites (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id UUID NOT NULL REFERENCES organisations(id),
    name            TEXT NOT NULL,
    address         TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Activity types offered
CREATE TABLE activities (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id       UUID NOT NULL REFERENCES organisations(id),
    name                  TEXT NOT NULL,
    description           TEXT,
    min_instructors       INT NOT NULL DEFAULT 1,
    preferred_instructors INT NOT NULL DEFAULT 2,
    max_participants      INT,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Registered instructors (volunteers)
CREATE TABLE instructors (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id       UUID NOT NULL REFERENCES organisations(id),
    name                  TEXT NOT NULL,
    email                 TEXT NOT NULL UNIQUE,
    phone                 TEXT,
    telegram_chat_id      TEXT,
    notification_channel  TEXT NOT NULL DEFAULT 'email'
                          CHECK (notification_channel IN ('email', 'telegram', 'whatsapp', 'sms')),
    active                BOOLEAN NOT NULL DEFAULT true,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Qualification level per instructor per activity
-- supervising: can run independently, supervise others, dual-supervise two activities
-- basic:       can run independently, can work alongside anyone
-- training:    can assist only, cannot be the sole responsible person
CREATE TABLE instructor_qualifications (
    instructor_id UUID NOT NULL REFERENCES instructors(id),
    activity_id   UUID NOT NULL REFERENCES activities(id),
    level         TEXT NOT NULL CHECK (level IN ('supervising', 'basic', 'training')),
    qualified_at  DATE NOT NULL,
    expires_at    DATE,
    PRIMARY KEY (instructor_id, activity_id)
);

-- Incoming booking requests from groups/public
CREATE TABLE enquiries (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id  UUID NOT NULL REFERENCES organisations(id),
    contact_name     TEXT NOT NULL,
    contact_email    TEXT NOT NULL,
    contact_phone    TEXT,
    group_name       TEXT NOT NULL,
    participant_count INT NOT NULL,
    requested_date   DATE NOT NULL,
    notes            TEXT,
    status           TEXT NOT NULL DEFAULT 'new'
                     CHECK (status IN ('new', 'canvassing', 'staffable', 'confirmed', 'declined', 'cancelled')),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Individual activities requested within an enquiry
-- Multiple activities can overlap in time — this drives the instructor demand calculation
CREATE TABLE enquiry_activities (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    enquiry_id        UUID NOT NULL REFERENCES enquiries(id),
    activity_id       UUID NOT NULL REFERENCES activities(id),
    site_id           UUID NOT NULL REFERENCES sites(id),
    start_time        TIMESTAMPTZ NOT NULL,
    end_time          TIMESTAMPTZ NOT NULL,
    participant_count INT NOT NULL
);

-- One poll record per instructor per enquiry
-- The poll covers the full requested time window, not individual activities
CREATE TABLE availability_polls (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    enquiry_id    UUID NOT NULL REFERENCES enquiries(id),
    instructor_id UUID NOT NULL REFERENCES instructors(id),
    token         UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    channel       TEXT NOT NULL CHECK (channel IN ('email', 'telegram', 'whatsapp', 'sms')),
    sent_at       TIMESTAMPTZ,
    expires_at    TIMESTAMPTZ NOT NULL,
    status        TEXT NOT NULL DEFAULT 'pending'
                  CHECK (status IN ('pending', 'sent', 'responded', 'expired')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (enquiry_id, instructor_id)
);

-- Instructor response to a poll
-- willing_to_dual_supervise is only meaningful when the enquiry has overlapping
-- activities and the instructor holds supervising-level qualification for both
CREATE TABLE availability_responses (
    id                        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    poll_id                   UUID NOT NULL UNIQUE REFERENCES availability_polls(id),
    response                  TEXT NOT NULL CHECK (response IN ('available', 'unavailable', 'maybe')),
    willing_to_dual_supervise BOOLEAN,
    responded_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    notes                     TEXT
);

-- Confirmed bookings (created when coordinator confirms an enquiry)
CREATE TABLE bookings (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    enquiry_id     UUID NOT NULL UNIQUE REFERENCES enquiries(id),
    confirmed_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    confirmed_by   TEXT NOT NULL,
    internal_notes TEXT
);

-- Which instructor is assigned to which activity within a booking
-- role = lead:           basic or supervising qualified, physically present, responsible
-- role = assistant:      any qualification level, supporting on the ground
-- role = dual_supervisor: supervising-qualified for both activities in a pair,
--                         responsible for two overlapping activities simultaneously
CREATE TABLE booking_assignments (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id          UUID NOT NULL REFERENCES bookings(id),
    enquiry_activity_id UUID NOT NULL REFERENCES enquiry_activities(id),
    instructor_id       UUID NOT NULL REFERENCES instructors(id),
    role                TEXT NOT NULL CHECK (role IN ('lead', 'assistant', 'dual_supervisor')),
    UNIQUE (booking_id, enquiry_activity_id, instructor_id)
);

-- Records dual supervision arrangements
-- Only valid when the instructor holds supervising-level qualification for both activities
-- and has explicitly opted in for this booking
CREATE TABLE dual_supervision_assignments (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id            UUID NOT NULL REFERENCES bookings(id),
    instructor_id         UUID NOT NULL REFERENCES instructors(id),
    enquiry_activity_id_1 UUID NOT NULL REFERENCES enquiry_activities(id),
    enquiry_activity_id_2 UUID NOT NULL REFERENCES enquiry_activities(id),
    opted_in_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (booking_id, instructor_id)
);

-- Tokenised iCal feed access per instructor (no login required)
CREATE TABLE instructor_calendar_tokens (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    instructor_id UUID NOT NULL UNIQUE REFERENCES instructors(id),
    token         UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Magic link tokens for passwordless auth
CREATE TABLE magic_links (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email      TEXT NOT NULL,
    token      UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    used       BOOLEAN NOT NULL DEFAULT false,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Active sessions after magic link verification
CREATE TABLE sessions (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email      TEXT NOT NULL,
    token      UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    role       TEXT NOT NULL CHECK (role IN ('admin', 'instructor')),
    subject_id UUID,  -- instructor id if role = instructor, null if admin
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

---

## Business Rules

### Instructor qualification levels

| Level | Can lead activity | Can assist | Can supervise new volunteers | Can dual-supervise |
|---|---|---|---|---|
| supervising | Yes | Yes | Yes | Yes (if qualified at this level for both activities) |
| basic | Yes | Yes | No | No |
| training | No | Yes | No | No |

### Dual supervision rules

A supervising instructor may be the responsible person for two simultaneously
running activities if:
1. They hold `supervising` level qualification for **both** activities
2. They have explicitly opted in for this specific booking
3. Each activity has at least one additional instructor committed (any level) on the ground

### Staffability calculation (per enquiry_activity)

An activity slot is **covered** if either:

**Option A — Direct coverage:**
- At least one instructor assigned with `role = lead` who holds `basic` or `supervising`
  qualification for this activity

**Option B — Dual supervision coverage:**
- One instructor assigned with `role = dual_supervisor` who holds `supervising`
  qualification for this activity AND the paired activity, with a corresponding
  `dual_supervision_assignments` record
- AND at least one additional instructor assigned with `role = assistant` (any level)

An enquiry reaches `staffable` status when all its `enquiry_activities` are covered.

### Assignment validation (enforced at API level)

- `role = lead` requires qualification level `basic` or `supervising` for the activity
- `role = dual_supervisor` requires qualification level `supervising` for both activities
  in the pair, and a `dual_supervision_assignments` record must be created alongside
- `role = assistant` is valid for any qualification level
- One instructor cannot be assigned to two overlapping activities unless they are
  recorded as `dual_supervisor` for that exact pair

---

## Workflow State Machine

```
[Public submits enquiry form]
          |
          v
        NEW
          |
          | Coordinator reviews, clicks "Start canvassing"
          v
    CANVASSING  <---- polls sent to all qualified instructors
          |
          | System recalculates after each response
          |
     +---------+
     |         |
     v         v
 STAFFABLE  UNDERSTAFFED (remains in CANVASSING, coordinator notified)
     |
     | Coordinator reviews assignments, clicks "Confirm booking"
     v
  CONFIRMED  ----> enquirer notified, instructor confirmations sent
     |
     | (if needed)
     v
  CANCELLED

From any pre-confirmed state:
  DECLINED  (coordinator action)
```

---

## Notification System

### Interface

```go
// internal/notify/notifier.go

type Message struct {
    Subject  string // used by email only
    Body     string // plain text
    HTMLBody string // email only, optional
    Link     string // the tokenised response URL
}

type Notifier interface {
    Send(ctx context.Context, instructor db.Instructor, msg Message) error
    Channel() string
}
```

Implementations for v1: `EmailNotifier`, `TelegramNotifier`

A dispatcher selects the correct notifier based on `instructor.notification_channel`,
falling back to email if the preferred channel is not configured or fails.

### Poll dispatch logic

When a coordinator initiates canvassing for an enquiry:

1. Identify all active instructors who hold any qualification level for any of the
   requested activities
2. Create one `availability_polls` record per instructor (channel = their preference,
   expires_at = 72 hours from now)
3. Dispatch notifications via the notifier
4. Update poll `status` to `sent`, set `sent_at`
5. Update enquiry `status` to `canvassing`

If the enquiry has overlapping activities and an instructor holds `supervising` level
for all overlapping activities, the poll message should include an additional
question: "These activities run simultaneously — would you be willing to supervise
both at once?"

### Tokenised response URL

```
GET /poll/:token
```

Renders a simple public page (no login required) showing:
- Enquiry date, time, activities
- Instructor name
- Response buttons: Available / Unavailable / Maybe
- Notes text field
- If applicable: "Willing to dual-supervise?" checkbox

```
POST /poll/:token
```

Accepts the response, creates `availability_responses` record, marks poll as
`responded`, recalculates staffability, notifies coordinator if status changes.

---

## API Endpoints

All JSON. Auth via session cookie (`belay_session`).

### Public (no auth)

```
GET  /                        Serves Vue app
GET  /poll/:token             Serves Vue app (poll response page)

POST /api/enquiries           Submit public enquiry
GET  /api/poll/:token         Get poll details for response page
POST /api/poll/:token         Submit poll response
```

### Auth

```
POST /api/auth/magic-link     Request magic link (body: {email})
GET  /api/auth/verify/:token  Verify magic link, set session cookie
POST /api/auth/logout         Clear session cookie
GET  /api/auth/me             Get current session info
```

### Admin (requires session with role = admin)

```
GET    /api/admin/enquiries              List enquiries (filterable by status)
GET    /api/admin/enquiries/:id          Get enquiry detail with activities,
                                         polls, responses
POST   /api/admin/enquiries/:id/canvass  Initiate canvassing
POST   /api/admin/enquiries/:id/confirm  Confirm booking
POST   /api/admin/enquiries/:id/decline  Decline enquiry

GET    /api/admin/instructors            List instructors
POST   /api/admin/instructors            Create instructor
GET    /api/admin/instructors/:id        Get instructor
PUT    /api/admin/instructors/:id        Update instructor
DELETE /api/admin/instructors/:id        Deactivate instructor (soft delete)

GET    /api/admin/activities             List activities
POST   /api/admin/activities             Create activity
PUT    /api/admin/activities/:id         Update activity

GET    /api/admin/sites                  List sites
POST   /api/admin/sites                  Create site
PUT    /api/admin/sites/:id              Update site

GET    /api/admin/bookings/:id           Get booking detail with assignments
POST   /api/admin/bookings/:id/assignments          Add assignment
DELETE /api/admin/bookings/:id/assignments/:aid     Remove assignment
POST   /api/admin/bookings/:id/dual-supervision     Create dual supervision record
DELETE /api/admin/bookings/:id/dual-supervision/:did Remove dual supervision record
```

### Instructor portal (requires session with role = instructor)

```
GET  /api/instructor/me          Get own profile
PUT  /api/instructor/me          Update notification preferences
GET  /api/instructor/bookings    List confirmed bookings where assigned
```

### iCal feed (no auth — token in URL)

```
GET  /ical/:token                Returns text/calendar for instructor's bookings
```

---

## Authentication

Magic link flow:

1. User submits email to `POST /api/auth/magic-link`
2. System looks up whether email belongs to an admin or a registered instructor
3. If found: generate `magic_links` record (expires 15 minutes), send email with link
4. If not found: return 200 anyway (do not leak whether email exists)
5. User clicks link: `GET /api/auth/verify/:token`
6. System validates token (not used, not expired), creates `sessions` record
   (expires 30 days), sets `belay_session` cookie (HttpOnly, Secure, SameSite=Strict)
7. Redirect to appropriate dashboard based on role

Admin emails are configured via environment variable `ADMIN_EMAILS` (comma-separated).
All other valid emails are instructor logins.

Session middleware checks `belay_session` cookie on protected routes, validates
against `sessions` table, and attaches session to request context.

---

## iCal Feed

`GET /ical/:token` — token looked up in `instructor_calendar_tokens`

Returns a `.ics` file containing:
- CONFIRMED bookings where the instructor has an assignment: status CONFIRMED
- Enquiries where instructor responded `available` or `maybe` but not yet confirmed:
  status TENTATIVE

Each event should include:
- Summary: activity names at site name
- Description: group name, participant count, role
- DTSTART / DTEND from `enquiry_activities` times
- UID: `booking-{booking_id}-{enquiry_activity_id}@belay`

---

## Background Jobs (River)

```
PollExpiryJob     — runs every hour, marks expired polls, notifies coordinator
                    if any enquiry is still in canvassing state with expired polls

ReminderJob       — runs daily, sends reminder to instructors who have not
                    responded to polls expiring within 24 hours
```

---

## Configuration (.env.example)

```
DATABASE_URL=postgres://belay:belay@localhost:5432/belay?sslmode=disable
PORT=8080
BASE_URL=http://localhost:8080
ADMIN_EMAILS=your@email.com

# Email (SMTP)
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_USER=
SMTP_PASS=
SMTP_FROM=belay@example.com

# Telegram
TELEGRAM_BOT_TOKEN=

# Session
SESSION_SECRET=change-me-in-production
```

---

## Docker Compose

```yaml
services:
  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: belay
      POSTGRES_PASSWORD: belay
      POSTGRES_DB: belay
    volumes:
      - postgres_data:/var/lib/postgresql/data
    ports:
      - "5432:5432"

  app:
    build: .
    ports:
      - "8080:8080"
    env_file: .env
    depends_on:
      - db

volumes:
  postgres_data:
```

---

## Seed Data

On first run, create:
- One default organisation record
- One default site record
- The six activities: Crate Stacking, Gladiator Climb, Zip Line, Climbing,
  Abseiling, Shooting

---

## MVP Scope

### In scope

- Organisation / site / activity / instructor CRUD (admin)
- Instructor qualification management (admin)
- Public enquiry submission form
- Coordinator enquiry dashboard (list, detail, status)
- Availability poll dispatch via email and Telegram
- Tokenised poll response page (public, no login)
- Staffability calculation and display on enquiry detail
- Coordinator assignment screen (manual, with validation)
- Dual supervision recording
- Booking confirmation — email to enquirer, confirmation to committed instructors
- Magic link auth for admin and instructor portal
- Instructor portal — profile, notification preferences
- iCal feed per instructor
- Background jobs: poll expiry, reminder

### Explicitly out of scope for v1

- WhatsApp integration
- SMS
- OAuth login
- Automated instructor assignment
- Payment or invoicing
- Participant management beyond headcount
- Multi-organisation onboarding
- Mobile app
- Public activity calendar

---

## Notes for Claude Code

- Use sqlc for all database queries — no raw query strings in handler code
- The staffability calculation lives entirely in `internal/staffing/staffing.go`
  and should be independently testable with no HTTP or database dependencies
- The notifier interface must be used throughout — no direct email or Telegram
  calls outside the `internal/notify` package
- All times stored as TIMESTAMPTZ, all time handling in UTC internally,
  display conversion uses the organisation timezone
- UUIDs throughout — no integer primary keys
- Soft delete for instructors (`active = false`), hard delete not permitted
- The Vue frontend is a separate Vite project inside `/web` — the Go server
  serves the built assets from `/web/dist` in production, proxies to Vite
  dev server in development
- Write table-driven tests for the staffability calculation covering:
  direct coverage, dual supervision coverage, overlapping activities,
  training-only coverage (should fail), mixed qualification levels
