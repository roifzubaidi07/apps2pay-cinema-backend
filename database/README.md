# Setup Database via pgAdmin

ERD diagram: [`../docs/database-erd.png`](../docs/database-erd.png) · Schema: [`schema.sql`](schema.sql)

## 1. Buat database

1. Buka **pgAdmin**
2. Connect ke PostgreSQL server lokal
3. Klik kanan **Databases** → **Create** → **Database...**
4. Name: `apps2pay_cinema`
5. Save

## 2. Import schema

1. Klik database `apps2pay_cinema` → **Query Tool**
2. Buka file [`schema.sql`](schema.sql) → copy all → paste → **Execute** (F5)
3. Pastikan tidak ada error

## 3. Import seed data

1. Di Query Tool yang sama (atau tab baru)
2. Buka file [`seed.sql`](seed.sql) → copy all → paste → **Execute** (F5)

## 4. Verifikasi

Jalankan query:

```sql
SELECT COUNT(*) AS users FROM users;
SELECT COUNT(*) AS schedules FROM show_schedules;
SELECT COUNT(*) AS show_seats FROM show_seats;
```

Hasil yang diharapkan:
- users: **2**
- schedules: **3**
- show_seats: **60**

## 5. Sesuaikan `.env`

Edit [`../.env`](../.env) jika kredensial PostgreSQL kamu berbeda:

```
DATABASE_URL=postgres://USERNAME:PASSWORD@localhost:5432/apps2pay_cinema?sslmode=disable
```

Ganti `USERNAME` dan `PASSWORD` sesuai setting pgAdmin / PostgreSQL lokal kamu.
