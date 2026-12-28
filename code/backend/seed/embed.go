// Package seeddata holds the reference records the first boot loads (internal/seed):
// the banks. Everything a visitor or the owner makes starts empty; the design's
// examples are test fixtures under internal/seed/testdata. The embed sits beside the
// file because a //go:embed pattern is resolved from the file that declares it.
package seeddata

import "embed"

// Files is banks.json.
//
//go:embed banks.json
var Files embed.FS
