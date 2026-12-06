DROP INDEX IF EXISTS bookings_active_ends_idx;
DROP INDEX IF EXISTS bookings_table_starts_idx;
DROP INDEX IF EXISTS bookings_guest_id_idx;

ALTER TABLE tables
    DROP CONSTRAINT IF EXISTS tables_number_positive,
    DROP CONSTRAINT IF EXISTS tables_capacity_positive;

ALTER TABLE guests
    ALTER COLUMN created_at DROP DEFAULT,
    ALTER COLUMN created_at DROP NOT NULL,
    ALTER COLUMN name DROP NOT NULL;
