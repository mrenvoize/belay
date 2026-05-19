-- Which activities are available at which sites
CREATE TABLE activity_sites (
    activity_id UUID NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
    site_id     UUID NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
    PRIMARY KEY (activity_id, site_id)
);

-- Which sites an instructor can teach a given activity at
-- Requires a matching instructor_qualifications row (same instructor+activity)
CREATE TABLE instructor_activity_sites (
    instructor_id UUID NOT NULL REFERENCES instructors(id) ON DELETE CASCADE,
    activity_id   UUID NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
    site_id       UUID NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
    PRIMARY KEY (instructor_id, activity_id, site_id)
);

-- Site requested by the group when submitting an enquiry
ALTER TABLE enquiries ADD COLUMN site_id UUID REFERENCES sites(id);
