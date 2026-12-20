package migrations

import "embed"

// FS embeds all SQL migration files for Goose.
//
//go:embed *.sql
var FS embed.FS
