## Why

The project is a new Go service (currently just an Echo v5 "Hello, Echo!" server in `src/server.go`) with no domain logic yet. The first user-facing capability it needs is **file transformation**: given an input file (JSON or YAML) and a set of configured rules, produce an output file whose field values have been modified according to those rules. This is the foundation of the product — every later feature (templating, validation, multi-format, batch) will build on it — so getting a tight, well-scoped MVP right is the priority.

## What Changes

- Add a transformation engine that reads an input file, applies a set of configurable rules to its structured contents, and writes the modified result to an output location.
- Support **JSON** and **YAML** as both input and output formats (format is detected from the input; for the MVP the output format matches the input format — cross-format conversion is explicitly out of scope).
- Define a rule schema that lets users describe field-level modifications declaratively (e.g. set / replace / rename / delete a field at a given JSONPath-like location), and load rules from a separate configuration file.
- Expose the transformation as a callable unit (library + minimal HTTP endpoint on the existing Echo server, e.g. `POST /transform`) so it can be exercised end-to-end.
- Add tests covering: rule loading, per-rule behavior on JSON and YAML, path-missing tolerance, and the end-to-end HTTP path.
- **Add a `jqQuery` parameter (multipart form part `jq`) that runs a jq expression over the parsed document using `github.com/itchyny/gojq`. When both `rules` and `jq` are supplied, `jq` wins; the response carries an `X-Warning` header to inform the caller that the rules were ignored.**

## Capabilities

### New Capabilities
- `rule-based-transformation`: the core engine — loads a rule configuration, applies rules to an in-memory data tree, and returns the transformed result. Defines the rule schema and execution model.
- `data-format-support`: parsing and serialization of the supported data formats (JSON, YAML) used by the transformation engine. Defines how format is detected and how a `Document` is materialized for the engine.
- `jq-query-transformation`: jq-based alternative transformation path — parses a jq expression with gojq, executes it against the parsed document, and returns the result. A single output value replaces the document; multiple values are wrapped in an array; empty output is an error.

### Modified Capabilities
- (none — `openspec/specs/` is empty, this is the first change.)

## Impact

- **New Go packages** under `src/` (e.g. `transform/`, `rules/`, `formats/`, `jq/`) — new directories and files only, no existing code is modified.
- **Existing entry point** `src/server.go` gains one new HTTP route; the "Hello, Echo!" handler is left in place for the MVP.
- **Dependencies**: add `gopkg.in/yaml.v3` (already in `go.sum` for test usage, will be promoted to a direct `require`) and `github.com/itchyny/gojq` (new, for the jq-based transformation path).
- **Test surface**: new `_test.go` files for engine, rule types, format adapters, jq adapter, and the HTTP handler.
- **Out of scope for this change**: cross-format conversion (JSON→YAML etc.), templating/expressions, validation, streaming, batch mode, authentication, persistence. These are intentionally deferred.
