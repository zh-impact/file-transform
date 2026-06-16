package rules

import "strings"

// Split returns the dot-separated segments of a path. A path with no
// dots yields a single-element slice. Empty segments (from leading,
// trailing, or consecutive dots) are preserved so callers can detect
// malformed paths explicitly.
func Split(path string) []string {
	return strings.Split(path, ".")
}
