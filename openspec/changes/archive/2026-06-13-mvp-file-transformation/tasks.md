## 1. Setup

- [x] 1.1 Promote `gopkg.in/yaml.v3` to a direct `require` in `go.mod` and run `go mod tidy`
- [x] 1.2 Create package directories: `src/formats`, `src/rules`, `src/transform`, `src/handler` (with placeholder `doc.go` files)

## 2. Data format support (`src/formats`)

- [x] 2.1 Define the `Format` enum and `Detect(name string) (Format, error)` covering `.json`, `.yaml`, `.yml`, and rejecting other extensions
- [x] 2.2 Implement `Parse(format Format, data []byte) (transform.Document, error)` using `encoding/json` for JSON and `gopkg.in/yaml.v3` for YAML
- [x] 2.3 Implement `Marshal(format Format, doc transform.Document) ([]byte, error)` mirroring the parser
- [x] 2.4 Add unit tests for `Detect` (each accepted extension, an unknown extension, a no-extension name)
- [x] 2.5 Add round-trip tests: parse a representative JSON object and array, marshal, re-parse, assert structural equality; same for YAML mapping and sequence

## 3. Path resolver (`src/rules`)

- [x] 3.1 Implement `Split(path string) []string` that splits on `.` with no allocation for empty segments
- [x] 3.2 Implement `Resolve(doc transform.Document, path string) (parent any, key any, ok bool)` with the array-vs-map branch described in the design
- [x] 3.3 Add unit tests for: top-level map key, nested map key, array element by index, deeply mixed path, missing path, out-of-range index, map key that is the string `"0"`

## 4. Rule schema and loader (`src/rules`)

- [x] 4.1 Define the `Op` type and constants `OpSet`, `OpRename`, `OpDelete`
- [x] 4.2 Define the `Rule` struct (`Path string`, `Op Op`, `Value any`, `To string`) with the YAML tags from the design
- [x] 4.3 Implement `Load(data []byte) ([]Rule, error)` that unmarshals a `{rules: [...]}` YAML document and validates each entry (op is one of the three, `set` has `value`, `rename` has `to`)
- [x] 4.4 Add a `LoadFile(path string) ([]Rule, error)` convenience wrapper
- [x] 4.5 Add unit tests for: valid rule file, unknown op, `set` missing value, `rename` missing `to`, malformed YAML

## 5. Transformation engine (`src/transform`)

- [x] 5.1 Define the `Document` type alias (`type Document = any`) and the typed `Error` sentinels (`ErrPathNotFound`, `ErrInvalidRule`, `ErrFormatUnsupported`)
- [x] 5.2 Implement `Apply(doc Document, rules []Rule) (Document, error)` that iterates rules in order and dispatches to per-op helpers
- [x] 5.3 Implement `applySet`, `applyRename`, `applyDelete` with the missing-path behavior from the specs (set creates intermediates; rename/delete on missing returns `ErrPathNotFound`)
- [x] 5.4 Add unit tests for: each op in isolation, set creating intermediates, set replacing array element, rename then set on the new key (ordering), rename on missing path returns error, delete on missing path returns error

## 6. HTTP handler (`src/handler`)

- [x] 6.1 Implement `Transform(c *echo.Context) error` that reads multipart parts `file` and `rules`, detects format from `file.Filename`, loads rules, runs the engine, and writes the marshaled output back with the correct `Content-Type`
- [x] 6.2 Map `ErrPathNotFound`, `ErrInvalidRule`, `ErrFormatUnsupported`, and unknown errors to HTTP 400 / 500 with a `{"error": "..."}` JSON body
- [x] 6.3 Add table-driven tests with `httptest`: JSON input + JSON output, YAML input + YAML output, unsupported extension → 400, missing rules part → 400, rename on missing path → 400

## 7. Server wiring (`src/server.go`)

- [x] 7.1 Register `POST /transform` in the existing Echo app, leaving the `GET /` handler untouched
- [x] 7.2 Manually verify with `curl`: start the server, POST a sample JSON + rules file, assert the response body matches expectations

## 8. Polish

- [x] 8.1 Add a top-level `README.md` section (or new file) describing the `/transform` endpoint with a complete `curl` example using both a JSON and a YAML input
- [x] 8.2 Run `go vet ./...` and `go test ./...` and resolve any issues
- [x] 8.3 Confirm `openspec validate --change mvp-file-transformation` passes

## 9. jq-based transformation (`src/jq`)

- [x] 9.1 Add `github.com/itchyny/gojq` as a direct `require` in `go.mod` and run `go mod tidy`
- [x] 9.2 Create `src/jq/` package with `doc.go` placeholder
- [x] 9.3 Implement `Run(query string, input any) (any, error)`: parse + compile + iterate; single value passes through, multiple values are wrapped in a `[]any`, zero values or runtime errors return an error
- [x] 9.4 Add unit tests: identity, field projection, parse error, runtime error, single value, multiple values wrapped, empty output
- [x] 9.5 Update `src/handler/handler.go` to accept a `jq` multipart part; if both `rules` and `jq` are present, run the jq path and set `X-Warning: rules were ignored, jqQuery was used`; if neither is present, return 400
- [x] 9.6 Add handler tests for: jq only, rules only, both (jq wins, header present), neither (400)
- [x] 9.7 Add a library example and a curl example using jq (e.g. `.user | (.name = "alice")`)
- [x] 9.8 Update `README.md` to document the `jq` part, the precedence rule, and the `X-Warning` header
- [x] 9.9 Run `go vet ./...`, `go test ./...`, and `openspec validate` and resolve any issues
- [x] 9.10 Make the `jq` part accept either a file upload (multipart file part) or a text value (multipart form field); the text value wins if both are present
