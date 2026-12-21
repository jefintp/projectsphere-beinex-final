package migrations

import "embed"

// Files contains versioned PostgreSQL migrations applied after Ent creates its schema.
//
//go:embed *.sql
var Files embed.FS
