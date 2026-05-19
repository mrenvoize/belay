ALTER TABLE enquiries
    DROP COLUMN IF EXISTS organisation_type,
    DROP COLUMN IF EXISTS end_date,
    DROP COLUMN IF EXISTS end_time;

ALTER TABLE organisations
    DROP COLUMN IF EXISTS terms_url;
