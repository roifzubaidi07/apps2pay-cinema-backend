# System Design — Platform Tiket Bioskop Online

Dokumen ini menjelaskan rancangan sistem pembelian tiket bioskop skala nasional untuk Backend Test APPS2PAY 2025 (Mitra Kasih Perkasa).

## 1. Gambaran Umum

Platform memungkinkan customer membeli tiket bioskop secara online kapan saja dari berbagai cabang di seluruh Indonesia. Setiap kursi yang dipilih tidak akan bisa dibeli orang lain (anti double-booking). Sistem juga mencatat restok kursi yang dibatalkan/expired dan mendukung refund/pembatalan dari pihak bioskop.

### Diagram Terkait

Sumber editable: [`apps2pay_cinema.drawio`](apps2pay_cinema.drawio) (4 tab di draw.io).

| Diagram | Tab draw.io | Export PNG |
|---------|-------------|------------|
| ERD database | ERD APPS2PAY Cinema Backend | [`database-erd.png`](database-erd.png) |
| Alur customer | Customer Booking Flow | [`customer-flow.png`](customer-flow.png) |
| Restock & refund bioskop | Admin Refund & Restock Flow | [`admin-refund-flow.png`](admin-refund-flow.png) |
| Topologi arsitektur | System Topology | [`system-topology.png`](system-topology.png) |

---

## 2. Pemilihan Tempat Duduk (PostgreSQL + Redis)

### Masalah

Banyak user bisa memilih kursi pada jadwal yang sama secara bersamaan. Tanpa mekanisme locking, kursi yang sama bisa terjual dua kali.

### Solusi

Kombinasi **Redis** (cache & distributed lock) dan **PostgreSQL** (source of truth):

| Komponen | Peran |
|----------|-------|
| **Redis** | Cache denah kursi per jadwal (`seatmap:{show_schedule_id}`) untuk read cepat; distributed lock per kursi |
| **PostgreSQL** | Tabel `show_seats` menyimpan status final setiap kursi per jadwal |

### Status Kursi

```
available → held → sold
                ↘ available (timeout / gagal bayar / refund)
sold → available (hanya jika refund/batal bioskop)
```

### Alur Hold Kursi

Lihat diagram: [`customer-flow.png`](customer-flow.png).

1. Customer membuka denah kursi → API baca cache Redis `seatmap:{show_schedule_id}`; jika cache miss, query PostgreSQL lalu populate Redis (TTL 5 menit).
2. Customer memilih kursi → API acquire Redis lock: `SET seat:{schedule_id}:{seat_id} {booking_id} NX EX 600`.
3. Dalam transaction PostgreSQL:
   ```sql
   UPDATE show_seats
   SET status = 'held', held_until = NOW() + INTERVAL '10 minutes', held_by_booking_id = :booking_id
   WHERE show_schedule_id = :schedule_id AND seat_id = :seat_id AND status = 'available';
   ```
4. Jika `UPDATE` tidak mengubah baris (kursi sudah diambil) → release Redis lock, kembalikan error ke user.
5. Customer melakukan pembayaran:
   - **Sukses** → status `sold`, Redis lock dihapus, cache seat map di-invalidate.
   - **Gagal / timeout** → worker/cron mengembalikan status ke `available`, release lock, invalidate cache.

### Anti Double-Booking

- Constraint `UNIQUE(show_schedule_id, seat_id)` di PostgreSQL.
- Conditional update hanya dari status `available`.
- Redis lock sebagai lapisan pertama untuk mengurangi race condition ke database.

### Performa

- Read denah kursi (hot path) dilayani Redis → mengurangi beban PostgreSQL saat traffic tinggi.
- Write (hold/sold) tetap melalui PostgreSQL transaction untuk konsistensi data.

---

## 3. Restock Tiket (Pencatatan & Pengembalian Kursi)

Lihat diagram: [`admin-refund-flow.png`](admin-refund-flow.png).

Restock = mengembalikan kursi ke status **available** sehingga bisa dijual kembali.

### Skenario Restock

| Skenario | Trigger | Aksi |
|----------|---------|------|
| Hold expired | Cron job (setiap 1 menit) | `held_until < NOW()` → status `available`, hapus Redis lock |
| Pembayaran gagal | Callback payment gateway | Booking `cancelled`, kursi terkait → `available` |
| Refund bioskop | Admin bioskop | Lihat bagian 4 |

### Pencatatan (Audit Trail)

Setiap perubahan status kursi dicatat di tabel `seat_audit_logs`:

- `show_seat_id`, `old_status`, `new_status`
- `reason` (contoh: `hold_expired`, `payment_failed`, `cinema_refund`)
- `created_at`, `created_by` (system / admin user id)

Tiket dengan status **sold** tidak di-restok otomatis — hanya jika ada pembatalan/refund resmi dari bioskop.

---

## 4. Refund / Pembatalan dari Pihak Bioskop

### Alur

1. Admin bioskop memilih booking yang akan dibatalkan (contoh: jadwal dibatalkan, gangguan teknis).
2. Sistem mengubah status booking → `cancelled_by_cinema`.
3. Insert record ke tabel `refunds`:
   - `booking_id`, `amount`, `reason`, `status` (`pending` → `processed`)
   - `initiated_by` = admin user id
4. Untuk setiap kursi terkait booking → update `show_seats.status = 'available'`.
5. Catat audit di `seat_audit_logs` dengan reason `cinema_refund`.
6. Invalidate cache Redis seat map untuk jadwal tersebut.
7. Proses pengembalian dana ke customer via payment gateway (webhook async).

### Status Booking

```
pending_payment → paid → (normal selesai)
pending_payment → cancelled (gagal bayar / hold expired)
paid → cancelled_by_cinema (refund bioskop)
```

---

## 5. Topologi Arsitektur

Lihat [`system-topology.png`](system-topology.png).

```
[Web/Mobile App]
       ↓
[Go REST API]
       ↓
[PostgreSQL] ← source of truth (booking, jadwal, status kursi)
       ↓
[Redis] ← cache seat map + distributed lock
       ↓
[Payment Gateway] (eksternal)
       ↓
[Cron/Worker] ← expire hold & auto-restock
```

### Komponen

- **Go REST API**: endpoint booking, jadwal, auth (Fase C).
- **PostgreSQL**: semua data persisten — lihat [`../database/schema.sql`](../database/schema.sql).
- **Redis**: cache read-heavy seat map; lock sementara saat hold.
- **Payment Gateway**: integrasi eksternal (Midtrans/Xendit/dll) via webhook callback.
- **Cron/Worker**: job background untuk expire hold dan restock otomatis.

---

## 6. Konsistensi dengan Database Design

| Konsep System Design | Representasi Database |
|---------------------|----------------------|
| Hold kursi | `show_seats.held_until`, `show_seats.held_by_booking_id` |
| Status kursi | `show_seats.status` (enum: available, held, sold) |
| Restock audit | `seat_audit_logs` |
| Refund bioskop | `refunds` + update `bookings.status` |
| Struktur bioskop nasional | `cities` → `branches` → `screens` → `seats` |
| Jadwal tayang | `show_schedules` (target CRUD Fase C) |

Lihat ERD: [`database-erd.png`](database-erd.png) (export dari tab **ERD APPS2PAY Cinema Backend** di [`apps2pay_cinema.drawio`](apps2pay_cinema.drawio))
