ALTER TABLE organisations
    DROP COLUMN IF EXISTS notify_on_staffable,
    DROP COLUMN IF EXISTS notify_on_poll_expiry;
