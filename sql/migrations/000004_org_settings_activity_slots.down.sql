ALTER TABLE enquiries ADD COLUMN activity_id UUID REFERENCES activities(id);

ALTER TABLE enquiry_activities
    ALTER COLUMN site_id    SET NOT NULL,
    ALTER COLUMN start_time SET NOT NULL,
    ALTER COLUMN end_time   SET NOT NULL;

ALTER TABLE organisations
    DROP COLUMN IF EXISTS auto_canvassing,
    DROP COLUMN IF EXISTS enquiry_form_info;
