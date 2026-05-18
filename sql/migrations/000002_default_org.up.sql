INSERT INTO organisations (name, slug, timezone)
SELECT 'My Organisation', 'default', 'Europe/London'
WHERE NOT EXISTS (SELECT 1 FROM organisations);
