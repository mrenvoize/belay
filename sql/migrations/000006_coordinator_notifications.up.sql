ALTER TABLE organisations
    ADD COLUMN notify_on_staffable    BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN notify_on_poll_expiry  BOOLEAN NOT NULL DEFAULT true;
