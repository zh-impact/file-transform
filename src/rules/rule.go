package rules

// Op identifies the kind of mutation a rule applies to a document.
type Op string

const (
	// OpSet assigns a literal value at the target path. If intermediate
	// maps in the path are missing they are created.
	OpSet Op = "set"

	// OpRename moves the value at Path to a new location To, removing
	// the original. Fails if Path does not exist.
	OpRename Op = "rename"

	// OpDelete removes the value at Path. Fails if Path does not exist.
	OpDelete Op = "delete"
)

// IsValid reports whether op is one of the supported rule operations.
func (o Op) IsValid() bool {
	switch o {
	case OpSet, OpRename, OpDelete:
		return true
	default:
		return false
	}
}

// Rule is a single declarative field-level modification to apply to a
// parsed document. The combination of fields that must be set depends on Op:
//
//   - OpSet:     Path, Value
//   - OpRename:  Path, To
//   - OpDelete:  Path
type Rule struct {
	Path  string `yaml:"path"`
	Op    Op     `yaml:"op"`
	Value any    `yaml:"value,omitempty"`
	To    string `yaml:"to,omitempty"`
}

// RulesFile is the top-level shape of a rule file: a list of rules under
// the "rules" key.
type RulesFile struct {
	Rules []Rule `yaml:"rules"`
}
