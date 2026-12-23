-- migrate:up
ALTER TABLE writings
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

-- migrate:down
ALTER TABLE writings
    DROP COLUMN updated_at;
