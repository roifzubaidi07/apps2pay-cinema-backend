-- APPS2PAY Cinema Backend — PostgreSQL Schema
-- Backend Test MKP 2025

BEGIN;

-- Extensions
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Enums
CREATE TYPE user_role AS ENUM ('admin', 'customer');
CREATE TYPE show_schedule_status AS ENUM ('scheduled', 'cancelled', 'completed');
CREATE TYPE seat_status AS ENUM ('available', 'held', 'sold');
CREATE TYPE booking_status AS ENUM (
    'pending_payment',
    'paid',
    'cancelled',
    'cancelled_by_cinema',
    'expired'
);
CREATE TYPE payment_status AS ENUM ('pending', 'success', 'failed');
CREATE TYPE refund_status AS ENUM ('pending', 'processed', 'rejected');

-- Users (Fase C: Login)
CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name       VARCHAR(150) NOT NULL,
    email           VARCHAR(255) NOT NULL UNIQUE,
    password_hash   VARCHAR(255) NOT NULL,
    role            user_role NOT NULL DEFAULT 'customer',
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Geographic & branch structure
CREATE TABLE cities (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(100) NOT NULL UNIQUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE branches (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    city_id     UUID NOT NULL REFERENCES cities(id) ON DELETE RESTRICT,
    name        VARCHAR(150) NOT NULL,
    address     TEXT,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (city_id, name)
);

CREATE TABLE screens (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    branch_id   UUID NOT NULL REFERENCES branches(id) ON DELETE RESTRICT,
    name        VARCHAR(100) NOT NULL,
    total_rows  SMALLINT NOT NULL CHECK (total_rows > 0),
    total_cols  SMALLINT NOT NULL CHECK (total_cols > 0),
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (branch_id, name)
);

CREATE TABLE seats (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    screen_id   UUID NOT NULL REFERENCES screens(id) ON DELETE CASCADE,
    row_label   VARCHAR(5) NOT NULL,
    seat_number SMALLINT NOT NULL CHECK (seat_number > 0),
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (screen_id, row_label, seat_number)
);

-- Movies
CREATE TABLE movies (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title           VARCHAR(255) NOT NULL,
    duration_min    SMALLINT NOT NULL CHECK (duration_min > 0),
    genre           VARCHAR(100),
    rating          VARCHAR(10),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Show schedules (Fase C: CRUD target)
CREATE TABLE show_schedules (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    movie_id        UUID NOT NULL REFERENCES movies(id) ON DELETE RESTRICT,
    branch_id       UUID NOT NULL REFERENCES branches(id) ON DELETE RESTRICT,
    screen_id       UUID NOT NULL REFERENCES screens(id) ON DELETE RESTRICT,
    start_time      TIMESTAMPTZ NOT NULL,
    end_time        TIMESTAMPTZ NOT NULL,
    price           NUMERIC(12, 2) NOT NULL CHECK (price >= 0),
    status          show_schedule_status NOT NULL DEFAULT 'scheduled',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (end_time > start_time)
);

CREATE INDEX idx_show_schedules_branch_start ON show_schedules (branch_id, start_time);
CREATE INDEX idx_show_schedules_movie ON show_schedules (movie_id);
CREATE INDEX idx_show_schedules_status ON show_schedules (status);

-- Seat status per show schedule (core locking table)
CREATE TABLE show_seats (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    show_schedule_id        UUID NOT NULL REFERENCES show_schedules(id) ON DELETE CASCADE,
    seat_id                 UUID NOT NULL REFERENCES seats(id) ON DELETE RESTRICT,
    status                  seat_status NOT NULL DEFAULT 'available',
    held_until              TIMESTAMPTZ,
    held_by_booking_id      UUID,
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (show_schedule_id, seat_id)
);

CREATE INDEX idx_show_seats_schedule_status ON show_seats (show_schedule_id, status);
CREATE INDEX idx_show_seats_held_until ON show_seats (held_until) WHERE status = 'held';

-- Bookings
CREATE TABLE bookings (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    show_schedule_id    UUID NOT NULL REFERENCES show_schedules(id) ON DELETE RESTRICT,
    booking_code        VARCHAR(20) NOT NULL UNIQUE,
    total_amount        NUMERIC(12, 2) NOT NULL CHECK (total_amount >= 0),
    status              booking_status NOT NULL DEFAULT 'pending_payment',
    expires_at          TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_bookings_user ON bookings (user_id);
CREATE INDEX idx_bookings_schedule ON bookings (show_schedule_id);
CREATE INDEX idx_bookings_status ON bookings (status);

-- FK from show_seats to bookings (deferred to avoid circular dependency)
ALTER TABLE show_seats
    ADD CONSTRAINT fk_show_seats_booking
    FOREIGN KEY (held_by_booking_id) REFERENCES bookings(id) ON DELETE SET NULL;

CREATE TABLE booking_seats (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id      UUID NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    show_seat_id    UUID NOT NULL REFERENCES show_seats(id) ON DELETE RESTRICT,
    price           NUMERIC(12, 2) NOT NULL CHECK (price >= 0),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (booking_id, show_seat_id)
);

-- Payments
CREATE TABLE payments (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id          UUID NOT NULL REFERENCES bookings(id) ON DELETE RESTRICT,
    amount              NUMERIC(12, 2) NOT NULL CHECK (amount >= 0),
    payment_method      VARCHAR(50),
    external_ref        VARCHAR(255),
    status              payment_status NOT NULL DEFAULT 'pending',
    paid_at             TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payments_booking ON payments (booking_id);

-- Refunds (cinema-initiated cancellation)
CREATE TABLE refunds (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id      UUID NOT NULL REFERENCES bookings(id) ON DELETE RESTRICT,
    amount          NUMERIC(12, 2) NOT NULL CHECK (amount >= 0),
    reason          TEXT NOT NULL,
    status          refund_status NOT NULL DEFAULT 'pending',
    initiated_by    UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    processed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_refunds_booking ON refunds (booking_id);

-- Audit trail for seat restock / status changes
CREATE TABLE seat_audit_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    show_seat_id    UUID NOT NULL REFERENCES show_seats(id) ON DELETE CASCADE,
    old_status      seat_status,
    new_status      seat_status NOT NULL,
    reason          VARCHAR(100) NOT NULL,
    booking_id      UUID REFERENCES bookings(id) ON DELETE SET NULL,
    created_by      UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_seat_audit_logs_show_seat ON seat_audit_logs (show_seat_id);

COMMIT;
