-- migrate:up
ALTER TABLE chapters
    ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();


-- migrate:down
ALTER TABLE chapters
    DROP COLUMN created_at,
    DROP COLUMN updated_at;
