ALTER TABLE enquiries
    DROP COLUMN IF EXISTS preferred_time,
    DROP COLUMN IF EXISTS date_flexible,
    DROP COLUMN IF EXISTS activity_id;
