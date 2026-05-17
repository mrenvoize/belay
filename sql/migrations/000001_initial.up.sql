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
