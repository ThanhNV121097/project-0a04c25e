// Package migrations holds the SQL files the server applies on boot. The embed
// sits beside the files because a //go:embed pattern is resolved from the file
// that declares it.
package migrations

import "embed"

// Files is every <version>_<name>.up.sql / .down.sql pair, flat in this folder.
//
//go:embed *.sql
var Files embed.FS
