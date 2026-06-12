# rule-based-transformation

## Purpose

Define the declarative rule schema and execution model used by the
transformation engine when the HTTP request supplies a `rules` part.

The engine loads a YAML rule file, applies each rule to an in-memory
data tree, and returns the modified tree. Three rule operations are
supported: `set`, `rename`, and `delete`. Paths use a dot-notation
syntax with numeric array-index support.

## Requirements

### Requirement: Rule schema
The system MUST define a rule as an object with a `path` string, an `op` enum, and an operation-specific payload. The supported `op` values MUST be `set`, `rename`, and `delete`. A rule file MUST be a YAML document with a top-level `rules` array of rule objects.

#### Scenario: Valid rule file is accepted
- **WHEN** a YAML document containing `rules:` followed by an array of objects with `path` and `op` is loaded
- **THEN** the loader returns one `Rule` value per entry, in order, with the op-specific payload populated

#### Scenario: Unknown op is rejected
- **WHEN** a rule with an `op` value other than `set`, `rename`, or `delete` is loaded
- **THEN** the loader returns a non-nil error and no rules

### Requirement: Path resolution with dot notation
The system MUST resolve a path string as a sequence of `.`-separated segments against a document tree. A segment MUST be interpreted as a map key when the current node is a map, and as a zero-based array index when the current node is an array. The resolver MUST report whether the final path was found.

#### Scenario: Resolve a top-level map key
- **WHEN** a path `user.name` is resolved against `{"user": {"name": "bob"}}`
- **THEN** the resolver reports the path as found at the value `"bob"`

#### Scenario: Resolve an array element by index
- **WHEN** a path `users.0.email` is resolved against `{"users": [{"email": "a@x"}]}`
- **THEN** the resolver reports the path as found at the value `"a@x"`

#### Scenario: Missing path is reported as not found
- **WHEN** a path `user.missing` is resolved against `{"user": {"name": "bob"}}`
- **THEN** the resolver reports the path as not found

### Requirement: Set operation
The system MUST support a `set` operation that assigns the supplied literal `value` at the target path. If an intermediate map in the path is absent, the system MUST create it. If the final node is absent, the system MUST create it. If the final node exists, the system MUST overwrite it.

#### Scenario: Set overwrites an existing scalar
- **WHEN** a `set` rule targets `user.name` with value `"alice"` and the document has `{"user": {"name": "bob"}}`
- **THEN** the resulting document is `{"user": {"name": "alice"}}`

#### Scenario: Set creates a missing intermediate map
- **WHEN** a `set` rule targets `metadata.env` with value `"prod"` and the document has `{}`
- **THEN** the resulting document is `{"metadata": {"env": "prod"}}`

#### Scenario: Set replaces an array element
- **WHEN** a `set` rule targets `items.1` with value `"x"` and the document has `{"items": ["a", "b", "c"]}`
- **THEN** the resulting document is `{"items": ["a", "x", "c"]}`

### Requirement: Rename operation
The system MUST support a `rename` operation that moves the value at the source `path` to a destination `to` path. The source MUST be removed. If the source path does not exist, the operation MUST fail with a non-nil error.

#### Scenario: Rename an existing key
- **WHEN** a `rename` rule targets `user.email` → `user.contact` and the document has `{"user": {"email": "a@x"}}`
- **THEN** the resulting document is `{"user": {"contact": "a@x"}}`

#### Scenario: Rename a missing source fails
- **WHEN** a `rename` rule targets a path that does not exist in the document
- **THEN** the engine returns a non-nil error and the document is left unchanged

### Requirement: Delete operation
The system MUST support a `delete` operation that removes the value at the target path. If the path does not exist, the operation MUST fail with a non-nil error.

#### Scenario: Delete an existing key
- **WHEN** a `delete` rule targets `legacy` and the document has `{"legacy": 1, "keep": 2}`
- **THEN** the resulting document is `{"keep": 2}`

#### Scenario: Delete a missing path fails
- **WHEN** a `delete` rule targets a path that does not exist in the document
- **THEN** the engine returns a non-nil error and the document is left unchanged

### Requirement: Rules apply in order
The engine MUST apply rules in the order they appear in the rule file. A mutation produced by an earlier rule MUST be visible to later rules operating on the same document.

#### Scenario: Later rule sees earlier rename
- **WHEN** a `rename` rule moves `a` to `b`, followed by a `set` rule on `b` with value `"v"`
- **THEN** the final document has `b` equal to `"v"` and `a` absent
