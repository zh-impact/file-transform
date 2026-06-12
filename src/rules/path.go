package rules

import (
	"strconv"
	"strings"
)

// Split returns the dot-separated segments of a path. A path with no
// dots yields a single-element slice. Empty segments (from leading,
// trailing, or consecutive dots) are preserved so callers can detect
// malformed paths explicitly.
func Split(path string) []string {
	return strings.Split(path, ".")
}

// Resolve walks path against doc and returns the deepest container it
// could reach, the final segment within that container, and whether the
// full path was found.
//
//   - When the final segment is found, parent[key] yields the value.
//   - When the final segment is missing, ok is false; the caller may
//     decide whether to treat the miss as an error or to create the
//     missing structure.
//
// Resolution rules:
//   - If the current node is a map[string]any, a segment is always a
//     string key (even if it is numeric).
//   - If the current node is a []any, a segment is parsed as a base-10
//     integer index. A non-numeric segment or an out-of-range index
//     resolves as "not found".
//   - Any other node type cannot be traversed into; the segment is
//     reported as not found with parent set to that scalar.
//
// The doc argument is `any` to keep this package free of dependencies
// on the transform package; callers typically pass a transform.Document.
func Resolve(doc any, path string) (parent any, key any, ok bool) {
	segments := Split(path)
	if len(segments) == 0 {
		return nil, nil, false
	}

	var current any = doc
	for i, seg := range segments {
		isLast := i == len(segments)-1
		switch node := current.(type) {
		case map[string]any:
			if isLast {
				_, present := node[seg]
				return node, seg, present
			}
			next, present := node[seg]
			if !present {
				return node, seg, false
			}
			current = next
		case []any:
			idx, err := strconv.Atoi(seg)
			if err != nil || idx < 0 || idx >= len(node) {
				if isLast {
					return node, seg, false
				}
				return node, seg, false
			}
			if isLast {
				return node, idx, true
			}
			current = node[idx]
		default:
			// Scalar or unexpected type — cannot traverse further.
			return current, seg, false
		}
	}
	// Unreachable: the loop always returns via the isLast branch or an
	// early return. This line satisfies the compiler.
	return nil, nil, false
}
