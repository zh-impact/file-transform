// Package transform applies a list of declarative rules to an in-memory
// data tree (parsed from JSON or YAML) and returns the modified tree.
package transform

import (
	"errors"
	"fmt"
	"strconv"

	"o3o.ooo/file-transform/src/rules"
)

// Document is the in-memory representation of a parsed JSON or YAML file.
// Maps are map[string]any, arrays are []any, leaves are primitive Go values
// (string, bool, nil, and numbers). JSON numbers decode to float64; YAML
// preserves int vs. float based on the source syntax.
type Document = any

// Sentinel errors returned by the engine and loader. Callers (notably the
// HTTP handler) compare against these with errors.Is to map failures to
// appropriate HTTP status codes.
var (
	// ErrPathNotFound is returned when an operation targets a path that
	// does not exist in the document. Applies to rename and delete.
	ErrPathNotFound = errors.New("transform: path not found")

	// ErrInvalidRule is returned when a rule is malformed: unknown op,
	// missing required fields, or a value that cannot be coerced.
	ErrInvalidRule = errors.New("transform: invalid rule")

	// ErrFormatUnsupported is returned by format adapters when given a
	// Format value they do not understand.
	ErrFormatUnsupported = errors.New("transform: format unsupported")
)

// ruleError wraps a sentinel with extra context so callers can both match
// the sentinel (errors.Is) and display a useful message.
func ruleError(sentinel error, format string, args ...any) error {
	return fmt.Errorf("%w: %s", sentinel, fmt.Sprintf(format, args...))
}

// Apply runs rules in order against doc and returns the resulting document.
// A non-nil error short-circuits the remaining rules. The input doc is never
// mutated: Apply works on a deep copy, so neither successful nor partially
// applied rules are visible to the caller through the original document.
func Apply(doc Document, rs []rules.Rule) (Document, error) {
	current := deepCopy(doc)
	for i, rule := range rs {
		var err error
		switch rule.Op {
		case rules.OpSet:
			current, err = applySet(current, rule.Path, rule.Value)
		case rules.OpRename:
			current, err = applyRename(current, rule.Path, rule.To)
		case rules.OpDelete:
			current, err = applyDelete(current, rule.Path)
		default:
			return nil, ruleError(ErrInvalidRule, "rule %d: unknown op %q", i, rule.Op)
		}
		if err != nil {
			return nil, fmt.Errorf("rule %d (%s %q): %w", i, rule.Op, rule.Path, err)
		}
	}
	return current, nil
}

// applySet walks the path, creating missing intermediate maps, and assigns
// value at the final segment. Existing array elements can be replaced, but
// arrays themselves are not created — set is a "modify in place" op for arrays.
func applySet(doc Document, path string, value any) (Document, error) {
	segments := splitPath(path)
	if len(segments) == 0 {
		return nil, ruleError(ErrInvalidRule, "set: empty path")
	}
	if doc == nil {
		doc = map[string]any{}
	}

	var current any = doc
	for i, seg := range segments {
		isLast := i == len(segments)-1
		switch node := current.(type) {
		case map[string]any:
			if isLast {
				node[seg] = value
				return doc, nil
			}
			next, present := node[seg]
			if !present {
				newMap := map[string]any{}
				node[seg] = newMap
				current = newMap
				continue
			}
			// Descend — only containers are valid intermediate nodes.
			if _, ok := next.(map[string]any); !ok {
				if _, ok := next.([]any); !ok {
					return nil, ruleError(ErrInvalidRule, "set: cannot traverse into non-container at %q", seg)
				}
			}
			current = next
		case []any:
			idx, err := strconv.Atoi(seg)
			if err != nil {
				return nil, ruleError(ErrInvalidRule, "set: %q is not a valid array index", seg)
			}
			if idx < 0 || idx >= len(node) {
				return nil, ruleError(ErrInvalidRule, "set: array index %d out of range (len=%d)", idx, len(node))
			}
			if isLast {
				node[idx] = value
				return doc, nil
			}
			current = node[idx]
		default:
			return nil, ruleError(ErrInvalidRule, "set: cannot traverse into non-container")
		}
	}
	return doc, nil
}

// applyRename reads the value at from, removes it, and writes it to to.
// Both paths may be nested; missing intermediates at the destination are
// created. The source must exist or ErrPathNotFound is returned.
func applyRename(doc Document, from string, to string) (Document, error) {
	val, ok := getAtPath(doc, splitPath(from))
	if !ok {
		return nil, ruleError(ErrPathNotFound, "rename: source %q not found", from)
	}
	doc, err := applyDelete(doc, from)
	if err != nil {
		return nil, err
	}
	return applySet(doc, to, val)
}

// applyDelete removes the value at path. The path must exist; the parent
// container must be a map (deleting from an array is not supported in MVP
// because of Go slice-header aliasing subtleties — document the limitation).
func applyDelete(doc Document, path string) (Document, error) {
	segments := splitPath(path)
	if len(segments) == 0 {
		return nil, ruleError(ErrInvalidRule, "delete: empty path")
	}
	last := segments[len(segments)-1]

	if len(segments) == 1 {
		// Target is the root.
		root, ok := doc.(map[string]any)
		if !ok {
			return nil, ruleError(ErrPathNotFound, "delete: root must be a map to delete %q", last)
		}
		if _, present := root[last]; !present {
			return nil, ruleError(ErrPathNotFound, "delete: %q", path)
		}
		delete(root, last)
		return doc, nil
	}

	// Walk to the parent of the final segment.
	var current any = doc
	for i := 0; i < len(segments)-1; i++ {
		seg := segments[i]
		switch node := current.(type) {
		case map[string]any:
			next, present := node[seg]
			if !present {
				return nil, ruleError(ErrPathNotFound, "delete: %q", path)
			}
			current = next
		case []any:
			idx, err := strconv.Atoi(seg)
			if err != nil || idx < 0 || idx >= len(node) {
				return nil, ruleError(ErrPathNotFound, "delete: %q", path)
			}
			current = node[idx]
		default:
			return nil, ruleError(ErrPathNotFound, "delete: %q", path)
		}
	}

	switch p := current.(type) {
	case map[string]any:
		if _, present := p[last]; !present {
			return nil, ruleError(ErrPathNotFound, "delete: %q", path)
		}
		delete(p, last)
	case []any:
		return nil, ruleError(ErrPathNotFound, "delete: target parent of %q is an array (not supported in MVP)", path)
	default:
		return nil, ruleError(ErrPathNotFound, "delete: %q", path)
	}
	return doc, nil
}

// getAtPath returns the value at path, or (nil, false) if any segment
// is missing. Walks both maps and arrays (with integer-indexed segments).
func getAtPath(doc Document, segments []string) (any, bool) {
	var current any = doc
	for _, seg := range segments {
		switch node := current.(type) {
		case map[string]any:
			next, present := node[seg]
			if !present {
				return nil, false
			}
			current = next
		case []any:
			idx, err := strconv.Atoi(seg)
			if err != nil || idx < 0 || idx >= len(node) {
				return nil, false
			}
			current = node[idx]
		default:
			return nil, false
		}
	}
	return current, true
}

// splitPath splits a dot-notation path into segments. It delegates to
// rules.Split so the path grammar has a single definition. Empty segments
// (from leading/trailing/consecutive dots) are preserved so callers can
// detect malformed paths explicitly.
func splitPath(path string) []string {
	return rules.Split(path)
}

// deepCopy returns a structurally independent copy of a parsed document.
// Maps and slices are cloned recursively; scalar leaves (string, bool,
// numbers, nil) are immutable and returned as-is. This lets Apply mutate
// freely without affecting the caller's document.
func deepCopy(v any) any {
	switch node := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(node))
		for k, val := range node {
			out[k] = deepCopy(val)
		}
		return out
	case []any:
		out := make([]any, len(node))
		for i, val := range node {
			out[i] = deepCopy(val)
		}
		return out
	default:
		return v
	}
}
