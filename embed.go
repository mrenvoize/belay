package belay

import "embed"

// MigrationFiles contains the SQL migration files embedded at build time.
//
//go:embed sql/migrations
var MigrationFiles embed.FS
