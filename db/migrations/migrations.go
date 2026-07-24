// Package migrations exposes the versioned SQL migrations embedded in the
// administration binary.
package migrations

import "embed"

// Files contains every versioned SQL migration in this directory.
//
//go:embed *.sql
var Files embed.FS
