// Package migrations embeds the SQL migration files so they ship inside the
// binary and can be applied at startup without external tooling.
package migrations

import "embed"

// Files holds all .sql migrations, applied in lexical order.
//
//go:embed *.sql
var Files embed.FS
