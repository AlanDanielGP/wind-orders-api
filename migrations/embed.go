package migrations

import "embed"

// Files contains the versioned goose migrations used by the migration command.
//
//go:embed *.sql
var Files embed.FS
