# APPS2PAY Cinema Backend — Backend Test MKP 2025

**Nama:** M Roif

Backend test Mitra Kasih Perkasa — platform pembelian tiket bioskop online.

## Isi Repository

| Bagian | Lokasi | Status |
|--------|--------|--------|
| A. System Design | [`docs/`](docs/) | Selesai |
| B. Database Design | [`database/`](database/) | Selesai |
| C. Skill Test (Go API) | [`cmd/api/`](cmd/api/) | Selesai |

## Prerequisites

- Go 1.22+
- PostgreSQL (via **pgAdmin**)
- Postman (opsional, untuk test API)

## Quick Start

### 1. Setup database di pgAdmin

Panduan lengkap: [`database/README.md`](database/README.md)

Ringkas:
1. Buat database `apps2pay_cinema` di pgAdmin
2. Execute [`database/schema.sql`](database/schema.sql) via Query Tool
3. Execute [`database/seed.sql`](database/seed.sql) via Query Tool

### 2. Setup environment

Copy dan sesuaikan kredensial PostgreSQL kamu:

```bash
cp .env.example .env
```

Contoh `.env`:
```
DATABASE_URL=postgres://postgres:YOUR_PASSWORD@localhost:5432/apps2pay_cinema?sslmode=disable
```

### 3. Jalankan API

```bash
go run ./cmd/api
```

Server berjalan di `http://localhost:8080`

## Demo Accounts

| Email | Password | Role |
|-------|----------|------|
| `admin@example.com` | `password123` | admin |
| `customer@example.com` | `password123` | customer |

> CRUD jadwal tayang hanya bisa diakses oleh **admin**.

## API Endpoints

### Public

| Method | Path | Deskripsi |
|--------|------|-----------|
| GET | `/health` | Health check |
| POST | `/api/v1/auth/login` | Login user, return JWT |

### Protected (Admin only)

Header: `Authorization: Bearer <token>`

| Method | Path | Deskripsi |
|--------|------|-----------|
| GET | `/api/v1/show-schedules` | List jadwal (`?page=1&limit=10`) |
| GET | `/api/v1/show-schedules/:id` | Detail jadwal |
| POST | `/api/v1/show-schedules` | Buat jadwal + auto-generate `show_seats` |
| PUT | `/api/v1/show-schedules/:id` | Update jadwal |
| DELETE | `/api/v1/show-schedules/:id` | Hapus jadwal |

### Contoh Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"admin@example.com\",\"password\":\"password123\"}"
```

### Contoh Create Schedule

```bash
curl -X POST http://localhost:8080/api/v1/show-schedules \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d "{\"movie_id\":\"55555555-5555-5555-5555-555555555501\",\"branch_id\":\"33333333-3333-3333-3333-333333333301\",\"screen_id\":\"44444444-4444-4444-4444-444444444401\",\"start_time\":\"2026-06-25T10:00:00+07:00\",\"price\":55000,\"status\":\"scheduled\"}"
```

`end_time` dihitung otomatis dari durasi film.

## Postman Collection

Import file: [`postman/APPS2PAY.postman_collection.json`](postman/APPS2PAY.postman_collection.json)

1. Import collection ke Postman
2. Jalankan **Login Admin** — token otomatis tersimpan
3. Jalankan request CRUD di folder **Show Schedules**

## System Design (A)

| Diagram | File |
|---------|------|
| Sumber editable (draw.io, 4 tab) | [`docs/apps2pay_cinema.drawio`](docs/apps2pay_cinema.drawio) |
| Alur customer | [`docs/customer-flow.png`](docs/customer-flow.png) |
| Restock & refund bioskop | [`docs/admin-refund-flow.png`](docs/admin-refund-flow.png) |
| Topologi arsitektur | [`docs/system-topology.png`](docs/system-topology.png) |
| Penjelasan teknis | [`docs/system-design.md`](docs/system-design.md) |

## Database Design (B)

| Diagram | File |
|---------|------|
| Sumber ERD (draw.io tab 1) | [`docs/apps2pay_cinema.drawio`](docs/apps2pay_cinema.drawio) |
| ERD (export) | [`docs/database-erd.png`](docs/database-erd.png) |
| Schema SQL | [`database/schema.sql`](database/schema.sql) |
| Seed data | [`database/seed.sql`](database/seed.sql) |
| Setup pgAdmin | [`database/README.md`](database/README.md) |
