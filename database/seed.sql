-- APPS2PAY Cinema Backend — Seed Data
-- Password untuk semua user demo: password123

BEGIN;

-- Fixed UUIDs for reproducible seed
-- Users (bcrypt hash of "password123", cost 10)
INSERT INTO users (id, full_name, email, password_hash, role) VALUES
    ('11111111-1111-1111-1111-111111111101', 'Admin Bioskop', 'admin@example.com',
     '$2b$10$DfbxwUOOBkyeoydgvJiguO4BfP/V6olrkEPKBBekvBU8.f8S1bM4W', 'admin'),
    ('11111111-1111-1111-1111-111111111102', 'Customer Demo', 'customer@example.com',
     '$2b$10$DfbxwUOOBkyeoydgvJiguO4BfP/V6olrkEPKBBekvBU8.f8S1bM4W', 'customer');

-- City & branch
INSERT INTO cities (id, name) VALUES
    ('22222222-2222-2222-2222-222222222201', 'Jakarta');

INSERT INTO branches (id, city_id, name, address) VALUES
    ('33333333-3333-3333-3333-333333333301', '22222222-2222-2222-2222-222222222201',
     'Cinema XXI Grand Indonesia', 'Jl. MH Thamrin No.1, Jakarta Pusat');

-- Screen: 5 rows (A-E) x 4 cols = 20 seats
INSERT INTO screens (id, branch_id, name, total_rows, total_cols) VALUES
    ('44444444-4444-4444-4444-444444444401', '33333333-3333-3333-3333-333333333301',
     'Studio 1', 5, 4);

-- Generate 20 seats (rows A-E, numbers 1-4)
INSERT INTO seats (id, screen_id, row_label, seat_number)
SELECT
    gen_random_uuid(),
    '44444444-4444-4444-4444-444444444401'::UUID,
    chr(64 + row_num),
    col_num
FROM generate_series(1, 5) AS row_num,
     generate_series(1, 4) AS col_num;

-- Movies
INSERT INTO movies (id, title, duration_min, genre, rating) VALUES
    ('55555555-5555-5555-5555-555555555501', 'Petualangan Galaksi', 142, 'Sci-Fi', '13+'),
    ('55555555-5555-5555-5555-555555555502', 'Cinta di Jakarta', 118, 'Romance', '17+');

-- Show schedules (3 jadwal)
INSERT INTO show_schedules (id, movie_id, branch_id, screen_id, start_time, end_time, price, status) VALUES
    ('66666666-6666-6666-6666-666666666601',
     '55555555-5555-5555-5555-555555555501',
     '33333333-3333-3333-3333-333333333301',
     '44444444-4444-4444-4444-444444444401',
     NOW() + INTERVAL '1 day' + TIME '10:00',
     NOW() + INTERVAL '1 day' + TIME '12:22',
     45000.00, 'scheduled'),
    ('66666666-6666-6666-6666-666666666602',
     '55555555-5555-5555-5555-555555555501',
     '33333333-3333-3333-3333-333333333301',
     '44444444-4444-4444-4444-444444444401',
     NOW() + INTERVAL '1 day' + TIME '14:00',
     NOW() + INTERVAL '1 day' + TIME '16:22',
     50000.00, 'scheduled'),
    ('66666666-6666-6666-6666-666666666603',
     '55555555-5555-5555-5555-555555555502',
     '33333333-3333-3333-3333-333333333301',
     '44444444-4444-4444-4444-444444444401',
     NOW() + INTERVAL '1 day' + TIME '19:00',
     NOW() + INTERVAL '1 day' + TIME '20:58',
     40000.00, 'scheduled');

-- Generate show_seats: all seats x all schedules = 60 rows, all available
INSERT INTO show_seats (show_schedule_id, seat_id, status)
SELECT ss.id, s.id, 'available'
FROM show_schedules ss
CROSS JOIN seats s
WHERE s.screen_id = ss.screen_id;

COMMIT;
