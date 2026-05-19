ALTER TABLE enquiries
    ADD COLUMN section TEXT CHECK (section IN ('Squirrels','Beavers','Cubs','Scouts','Explorers','Network','Other'));
