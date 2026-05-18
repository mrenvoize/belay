# Belay

Activity booking and instructor availability management for volunteer-led outdoor activity sites.

Groups submit enquiries online. Belay polls your registered instructors to find out who's available, tracks their responses, and lets your coordinator confirm a booking once enough cover is in place. Instructors get a magic-link email for each availability request — no accounts required.

The name comes from the climbing term for managing a safety rope: fitting for the instructor oversight model at the heart of the system.

---

## How it works

### 1. Enquiry

A group submits the public booking form with their contact details, preferred date and time, number of participants, and the activities they want. They immediately receive a confirmation email.

If **auto-canvassing** is enabled, Belay instantly sends availability polls to all qualified instructors. If it's off, the coordinator reviews the enquiry first and triggers canvassing manually.

### 2. Canvassing

Each instructor receives an email with a unique link. They click it, see the session details — group, date, activities, their qualification level for each activity — and respond: **Available**, **Maybe**, or **Unavailable**. No login required.

Instructors who haven't responded within 24 hours receive an automatic reminder. Polls expire after 48 hours.

### 3. Staffable

As responses come in, Belay checks whether every activity slot now has at least one available instructor with the right qualification (basic or supervising). When all slots are covered, the enquiry status automatically advances to **Staffable**.

### 4. Confirmed

The coordinator clicks **Confirm booking**. Belay creates a booking record, auto-assigns the available qualified instructors to their slots, and the enquiry moves to **Confirmed**. Instructors' confirmed sessions appear in their personal iCal feed.

---

## Features

**Public**
- Booking enquiry form with activity picker, preferred date/time, and date-flexibility flag
- Configurable information block at the top of the form (set in admin settings)
- Confirmation email on submission

**Canvassing and availability**
- Magic-link availability polls sent by email (no instructor accounts needed)
- Per-activity qualification badge on the poll page so instructors know in what capacity they'd be serving
- Auto-canvassing on enquiry submission (configurable)
- Automatic staffability detection — enquiry advances to Staffable when all slots are covered
- 24-hour reminder emails for unanswered polls
- Manual chase button for individual instructors who haven't responded
- Admin can trigger canvassing manually at any time

**Admin**
- Enquiry list with status filter
- Enquiry detail: contact info, activity slots, poll responses, booking assignments
- Add, edit, and remove activity slots on an enquiry (with optional message to the enquiree)
- Confirm or decline enquiries
- Instructor management: create, edit, deactivate
- Qualification management: set level (training / basic / supervising), renewal dates, quick-renew
- Activity and site management
- Settings: auto-canvassing toggle, enquiry form information text

**Instructor portal**
- Profile and notification preferences
- My bookings list
- Qualifications with expiry status and renewal reminders
- iCal calendar feed for confirmed bookings (subscribe in Google Calendar, Apple Calendar, Outlook, etc.)

---

## Booking statuses

| Status | Meaning |
|---|---|
| `new` | Enquiry received, not yet canvassed |
| `canvassing` | Availability polls sent, waiting for responses |
| `staffable` | All slots have qualified cover — ready to confirm |
| `confirmed` | Booking confirmed, instructors assigned |
| `declined` | Enquiry declined by coordinator |

---

## Qualification levels

| Level | Can lead a session? |
|---|---|
| `training` | No — observer/trainee only |
| `basic` | Yes — can lead as sole instructor |
| `supervising` | Yes — can also dual-supervise two simultaneous sessions |

---

## Application URLs

| URL | Who it's for |
|---|---|
| `/` | Public booking enquiry form |
| `/login` | Magic-link login for admins and instructors |
| `/poll/:token` | Instructor availability poll (linked from email) |
| `/admin` | Admin dashboard |
| `/admin/enquiries` | Enquiry list |
| `/admin/enquiries/:id` | Enquiry detail and actions |
| `/admin/instructors` | Instructor management |
| `/admin/activities` | Activity types |
| `/admin/sites` | Sites |
| `/admin/settings` | System settings |
| `/instructor` | Instructor profile and iCal URL |
| `/instructor/qualifications` | Instructor's qualifications |
| `/instructor/bookings` | Instructor's confirmed bookings |

---

## Getting started

### Production deployment

See the **[production deployment section in CONTRIBUTING.md](CONTRIBUTING.md#running-in-production)** for Docker Compose instructions.

The minimum configuration:

```bash
cp .env.example .env
# Edit .env:
#   SESSION_SECRET — generate with: openssl rand -hex 32
#   ADMIN_EMAILS   — comma-separated list of admin email addresses
#   BASE_URL       — public URL, e.g. https://belay.example.com
#   SMTP_*         — required for magic links and notifications
#   DATABASE_URL   — update host to 'db' when using Docker Compose
```

```bash
docker compose up --build -d
```

Navigate to `BASE_URL/login`, request a magic link with an admin email, and you're in.

### First-time admin setup

1. Go to **Settings** and optionally enable auto-canvassing and set an enquiry form message.
2. Go to **Activities** and add the activity types your site offers.
3. Go to **Sites** and add your locations (optional — slots can be left without a site assignment initially).
4. Go to **Instructors** and add your instructor pool with their qualifications.

### Configuration reference

| Variable | Default | Required | Description |
|---|---|---|---|
| `DATABASE_URL` | `postgres://belay:belay@localhost:5432/belay?sslmode=disable` | Yes | PostgreSQL connection string |
| `PORT` | `8080` | No | HTTP listen port |
| `BASE_URL` | `http://localhost:8080` | Yes | Public URL (used in email links) |
| `ADMIN_EMAILS` | — | Yes | Comma-separated admin email addresses |
| `SESSION_SECRET` | — | **Yes** | Secret key for sessions. Server will not start without this. |
| `SMTP_HOST` | — | For email | SMTP server hostname |
| `SMTP_PORT` | `587` | No | SMTP port |
| `SMTP_USER` | — | For email | SMTP username |
| `SMTP_PASS` | — | For email | SMTP password |
| `SMTP_FROM` | `belay@example.com` | For email | Sender address |
| `TELEGRAM_BOT_TOKEN` | — | For Telegram | Bot token from @BotFather |
| `VITE_DEV_URL` | — | Dev only | Proxy frontend requests here (e.g. `http://localhost:5173`) |

---

## Contributing / development setup

See [CONTRIBUTING.md](CONTRIBUTING.md).
