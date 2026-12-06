UPDATE guests SET name = '' WHERE name IS NULL;
UPDATE guests SET created_at = now() WHERE created_at IS NULL;
ALTER TABLE guests
    ALTER COLUMN name SET NOT NULL,
    ALTER COLUMN created_at SET NOT NULL,
    ALTER COLUMN created_at SET DEFAULT now();

ALTER TABLE tables
    ADD CONSTRAINT tables_capacity_positive CHECK (capacity > 0),
    ADD CONSTRAINT tables_number_positive CHECK (number > 0);

CREATE INDEX IF NOT EXISTS bookings_guest_id_idx ON bookings (guest_id, starts_at DESC);
CREATE INDEX IF NOT EXISTS bookings_table_starts_idx ON bookings (table_id, starts_at);
CREATE INDEX IF NOT EXISTS bookings_active_ends_idx ON bookings (ends_at) WHERE status = 'active';
