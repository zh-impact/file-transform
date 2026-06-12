## Context

The project (`o3o.ooo/file-transform`) is a fresh Go module — the only code today is a 15-line `src/server.go` that starts an Echo v5 HTTP server on `:1323` and responds `Hello, Echo!` to `GET /`. `go.mod` already pins `github.com/labstack/echo/v5` and `gopkg.in/yaml.v3` (the latter currently only in `go.sum` as a test transitive — it will be promoted to a direct require for this change).

The product goal of the MVP is "transform a file by rules": given a JSON or YAML input and a set of declarative field-level rules, produce a new JSON or YAML output whose contents have been modified accordingly. This is **not** a format converter (JSON→YAML etc.) and it is **not** a templating engine. The transformation operates on the parsed in-memory data tree.

Two separable concerns drive the package layout:
1. **Rule engine** — load rules, navigate the data tree, apply a modification, and produce a new tree.
2. **Format I/O** — read a file from disk (or an HTTP upload), parse it into the in-memory tree, and write a tree back out.

The MVP is delivered as both a Go library package and one HTTP route (`POST /transform`) on the existing Echo server, so the engine can be exercised end-to-end without an extra runner.

## Goals / Non-Goals

**Goals:**
- Apply a list of field-level rules to a parsed JSON or YAML document and emit the result in the same format as the input.
- Support a small, well-defined rule vocabulary: `set`, `rename`, `delete`.
- Address fields with a **dot-path with array-index** notation (e.g. `users.0.email`, `metadata.tags`), with clear behavior when a path is missing.
- Detect format from the file extension (`.json` / `.yaml` / `.yml`) and parse accordingly. Write output using the same format.
- Expose the engine as both a callable Go function and an `POST /transform` HTTP endpoint accepting multipart form uploads (input file + rules file).
- Unit tests for each rule op, the path resolver, both format adapters, and the HTTP handler.

**Non-Goals:**
- Cross-format conversion (JSON↔YAML). The MVP output format always matches the input.
- Expressions / templating inside rule values (e.g. `${env.USER}`). Values are taken literally.
- Schema validation of input documents.
- Streaming for very large files. MVP loads the whole document in memory.
- Batch / multi-file transforms in a single call.
- Authentication, persistence, or any non-transformation middleware.
- A full JSONPath implementation (filters, wildcards, recursive descent). Dot-path with numeric array indices is the entire scope.

## Decisions

### 1. In-memory document model: `any` (a.k.a. `interface{}`)
We represent the parsed tree as Go's `any` value: `map[string]any` for objects, `[]any` for arrays, primitives for scalars. This is exactly what `encoding/json` and `gopkg.in/yaml.v3` already produce, so there is no marshalling layer and no custom AST. A `Document` is just a type alias for clarity at the API boundary.

**Why not a dedicated tree type?** It would require a parser → AST → adapter layer for both formats and double the mapping code. For the MVP scope, the extra complexity is not justified.

### 2. Path notation: dot-path with array indices
Paths are strings like `users.0.email`, `metadata.tags`, or `version`. Segments are split on `.`; a segment that parses as an integer is treated as an array index, otherwise as a map key. The resolver returns `(parent, key, ok)` so the applier can decide what to do on a miss.

**Why not full JSONPath?** Full JSONPath is a non-trivial dep and has features (filters, wildcards, recursive descent) we don't need. A 40-line internal resolver covers every real MVP use case and keeps `go.mod` lean. We can swap it for a library later without changing the rule schema.

### 3. Rule schema (YAML)
A rule file is a YAML document with this shape:
```yaml
rules:
  - path: "user.name"
    op: set
    value: "alice"
  - path: "user.email"
    op: rename
    to: "user.contact"
  - path: "legacy"
    op: delete
```
Three ops only (`set` / `rename` / `delete`) — sufficient for the MVP, easy to test exhaustively, and the schema can be extended with new ops later without breaking the loader.

Rules are loaded from a separate file (passed alongside the input file), not embedded in the input. This keeps the rule configuration auditable and reusable across inputs.

### 4. Format detection: file extension
- `.json` → JSON
- `.yaml` / `.yml` → YAML
- Anything else → 400 with a clear error message.

Detection happens once, in the HTTP handler / `Load` function, and the result is passed down to the parser. We do **not** sniff content — extension is reliable for this product and avoids ambiguity (YAML is a superset of JSON, so sniffing would be brittle).

### 5. Package layout
```
src/
  server.go                  # existing; add POST /transform route
  transform/
    transform.go             # Engine: Apply(doc Document, rules []Rule) (Document, error)
    transform_test.go
  rules/
    rule.go                  # Rule type, Op enum, Load(yaml []byte) ([]Rule, error)
    rule_test.go
    path.go                  # Resolve, Split helpers
    path_test.go
  formats/
    format.go                # Format enum, Detect(name), Reader, Writer funcs
    json.go                  # jsonReader, jsonWriter
    yaml.go                  # yamlReader, yamlWriter
    format_test.go
  jq/
    jq.go                    # Run(query string, input any) (any, error) using gojq
    jq_test.go
  handler/
    transform.go             # HTTP handler: multipart → engine → response
    transform_test.go        # uses httptest
```
The engine knows nothing about HTTP or file I/O. The handler is the only place that touches `multipart` and `os`.

### 6. HTTP endpoint: `POST /transform`, multipart
Up to three parts:

| part   | meaning                                                                | required? |
|--------|------------------------------------------------------------------------|-----------|
| `file` | the input document (JSON or YAML; format from extension)               | yes       |
| `rules`| a YAML file of declarative field-level rules                            | no        |
| `jq`   | a jq expression (using `github.com/itchyny/gojq`)                       | no        |

Exactly one of `rules` or `jq` should be supplied. If **both** are supplied, **`jq` wins and the response carries an `X-Warning: rules were ignored, jqQuery was used` header**. If neither is supplied, the handler returns 400 with a clear message. The response is the transformed file as an `application/json` or `application/x-yaml` attachment. The `Content-Type` response header carries the format so curl/CLI usage is obvious.

**Why multipart?** Users almost always have the files on disk; multipart avoids a base64 round-trip and keeps payloads small in the wire format. We can add a JSON-body variant later if API clients need it.

**Why `jq` as a separate part (not embedded in the rules YAML)?** Keeps the two transformation paths orthogonal. Users who only need jq don't have to write a stub rules file, and the loader doesn't have to grow a "mode" flag.

**Why a response header for the warning (not a body field)?** The body is the transformed document in a content-specific format (JSON or YAML), and we don't want to wrap it in an envelope that would break naive `curl | jq` pipelines. Headers are the standard way to surface metadata and are easy for programmatic clients to read.

### 7. Error handling: typed errors → HTTP status
The engine returns plain `error` values. The handler maps a small set of sentinels (`ErrFormatUnsupported`, `ErrPathNotFound`, `ErrInvalidRule`) to 400, anything else to 500. The error body is always `{"error": "<message>"}` so the contract is uniform.

### 8. Dependencies
- `gopkg.in/yaml.v3` is promoted to a direct `require` (already in `go.sum`).
- `github.com/labstack/echo/v5` is already direct.
- `github.com/itchyny/gojq` is a new direct `require` for the jq-based transformation path.
- **No other new third-party deps.** The path resolver is internal; multipart is in the standard library; tests use the standard library + Echo's `httptest` helpers.

## Risks / Trade-offs

- **[Path collision between map keys and array indices]** — a map key `"0"` would be parsed as an int and break. → Mitigation: the resolver tries numeric parse *only* when the current node is `[]any`; otherwise the segment is a string key. Document this in the rule schema docs.
- **[In-memory only]** — multi-MB inputs will load fully. → Mitigation: the MVP is explicitly not a streaming transformer; document the limit and revisit if/when users hit it.
- **[Rule set is evaluated in order, mutations are not isolated]** — a rule that renames a path another later rule targets will fail with `ErrPathNotFound`. → Mitigation: this is the correct, predictable behavior; document it. We do not implement rule reordering.
- **[Output format always equals input format]** — a user wanting JSON→YAML must run the tool twice (or we add it later). → Mitigation: explicit non-goal in the proposal; design the `Format` enum so a future cross-format API is a one-line change.
- **[No rule dry-run / preview]** — a bad rule against a production-shaped file mutates it immediately. → Mitigation: the engine returns the new document in memory; the handler only writes the response body. No file is written to disk server-side in the MVP.
- **[Missing-path behavior]** — `set` on a missing intermediate creates it (maps only); `rename` and `delete` on a missing path are errors. Documented in the spec.

## Migration Plan

Not applicable — this is the first feature. There is no existing system to migrate. Rollback is `git revert` of the change. If the `POST /transform` route causes issues in any environment, the route can be removed in a single commit (handler is isolated in `src/handler/transform.go`).

## Open Questions

- **Rule op vocabulary beyond the three:** do we need `append` (push to array) or `merge` (deep-merge map) before any real user feedback, or do we wait? — *Proposal calls these out of scope; revisit after first user.*
- **Path syntax for "create intermediate maps on set":** should `set` with `path: "a.b.c"` and no `a` create the maps? — *Default yes for the MVP; if this surprises users we can add an `op: create` variant.*
- **Where the rules file is loaded from on disk for library users:** a `rules.LoadFile(path)` helper vs. a `[]byte`-only API? — *Both: `Load(b []byte)` is the primitive, `LoadFile` is a thin convenience wrapper.*
