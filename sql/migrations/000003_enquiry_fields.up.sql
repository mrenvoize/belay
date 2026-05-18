ALTER TABLE enquiries
    ADD COLUMN preferred_time TEXT,
    ADD COLUMN date_flexible  BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN activity_id    UUID REFERENCES activities(id);
