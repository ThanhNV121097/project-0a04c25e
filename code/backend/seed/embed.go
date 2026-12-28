// Package seeddata holds the demo records the first boot loads (internal/seed). The
// embed sits beside the files because a //go:embed pattern is resolved from the file
// that declares it.
package seeddata

import "embed"

// Files is <collection>.json for each of the eight collections.
//
//go:embed *.json
var Files embed.FS
