ALTER TABLE activities ADD COLUMN stations_count INT NOT NULL DEFAULT 1;

CREATE TABLE activity_qualification_rules (
    activity_id             UUID NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
    qualification_level     TEXT NOT NULL CHECK (qualification_level IN ('supervising', 'basic', 'training')),
    direct_stations         INT NOT NULL DEFAULT 1,
    max_supervised_trainees INT NOT NULL DEFAULT 0,
    PRIMARY KEY (activity_id, qualification_level)
);
