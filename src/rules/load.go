package rules

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Load parses a rule file (a YAML document of the shape `{rules: [...]}`)
// and returns the validated slice of rules.
//
// Each rule is validated:
//   - Op must be one of OpSet, OpRename, OpDelete
//   - OpSet rules must have a non-nil Value
//   - OpRename rules must have a non-empty To
//
// Validation failures return errors that wrap the package's sentinel
// (rules.ErrInvalidRule) so callers can match with errors.Is.
func Load(data []byte) ([]Rule, error) {
	var file RulesFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("rules: parse: %w", err)
	}
	out := make([]Rule, 0, len(file.Rules))
	for i, r := range file.Rules {
		if !r.Op.IsValid() {
			return nil, fmt.Errorf("%w: rule %d: unknown op %q", ErrInvalidRule, i, r.Op)
		}
		if r.Path == "" {
			return nil, fmt.Errorf("%w: rule %d: path is empty", ErrInvalidRule, i)
		}
		switch r.Op {
		case OpSet:
			if r.Value == nil {
				return nil, fmt.Errorf("%w: rule %d: op=set requires a value", ErrInvalidRule, i)
			}
		case OpRename:
			if r.To == "" {
				return nil, fmt.Errorf("%w: rule %d: op=rename requires a non-empty 'to'", ErrInvalidRule, i)
			}
		}
		out = append(out, r)
	}
	return out, nil
}

// LoadFile is a convenience wrapper around Load that reads a file from disk.
func LoadFile(path string) ([]Rule, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("rules: read %q: %w", path, err)
	}
	return Load(data)
}

// ErrInvalidRule is the sentinel returned for malformed rules. It is also
// re-exported from the transform package, so callers can use either.
var ErrInvalidRule = fmt.Errorf("rules: invalid rule")
