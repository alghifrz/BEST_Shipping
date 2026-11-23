// Package migrations embeds goose SQL migration files for cmd/migrate and tests.
package migrations

import "embed"

// FS holds all *.sql migration files at the package root.
//
//go:embed *.sql
var FS embed.FS
