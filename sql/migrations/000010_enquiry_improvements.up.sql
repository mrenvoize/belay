ALTER TABLE enquiries
    ADD COLUMN organisation_type TEXT,
    ADD COLUMN end_date          DATE,
    ADD COLUMN end_time          TEXT;

ALTER TABLE organisations
    ADD COLUMN terms_url TEXT;
