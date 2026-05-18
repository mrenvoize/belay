-- Organisation-level settings
ALTER TABLE organisations
    ADD COLUMN auto_canvassing   BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN enquiry_form_info TEXT;

-- Activity slots no longer require site/times at submission — admin fills those in
ALTER TABLE enquiry_activities
    ALTER COLUMN site_id    DROP NOT NULL,
    ALTER COLUMN start_time DROP NOT NULL,
    ALTER COLUMN end_time   DROP NOT NULL;

-- Activity is now captured via enquiry_activities rows, not a scalar FK
ALTER TABLE enquiries DROP COLUMN activity_id;
