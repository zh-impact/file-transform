# file-transform

A small Go service that transforms a JSON or YAML file's contents by a set of
declarative rules. **Not** a format converter — the input format and the
output format are always the same.

## Build & run

```sh
go build -o bin/file-transform ./src
./bin/file-transform
```

The server listens on `:1323`.

## Endpoints

### `GET /`

Health check. Returns `Hello, Echo!`.

### `POST /transform`

Applies a transformation (rules or jq) to a data file and returns the result.

**Request:** `multipart/form-data` with these parts:

| part   | required?          | description                                          |
|--------|--------------------|------------------------------------------------------|
| `file` | yes                | the input document (JSON or YAML; format from ext)   |
| `rules`| one of rules / jq  | a YAML file of rules (see schema below)              |
| `jq`   | one of rules / jq  | a jq expression (executed by `github.com/itchyny/gojq`) |

The `jq` value can be sent either as a multipart **file part** (`-F "jq=@query.jq"`)
or as a plain multipart **form field** (`-F "jq=."`). The two forms are
equivalent; the form field wins if both are present.

Exactly one of `rules` or `jq` must be supplied. If **both** are supplied,
**`jq` wins** and the response carries an `X-Warning` header with value
`rules were ignored, jqQuery was used`.

**Response:** the transformed document, same format as the input, with a
matching `Content-Type`:

- `application/json` for `.json`
- `application/x-yaml` for `.yaml` / `.yml`

**jq value semantics:**

- A single jq output value replaces the document as-is.
- Multiple jq output values are wrapped in a `[]any` (in iteration order).
- Zero jq output values (e.g. `empty`) is an error: `jq: query produced no values`.

**Error responses:** 4xx / 5xx with body `{"error": "..."}`.

## Rule schema

A rule file is YAML with a top-level `rules` array. Three operations are
supported:

```yaml
rules:
  - path: "user.name"
    op: set
    value: "alice"          # any literal value

  - path: "user.email"
    op: rename
    to: "user.contact"

  - path: "legacy"
    op: delete
```

**Path notation:** dot-separated segments. A segment is a map key when the
current node is a map, and a zero-based integer index when the current node is
an array. Examples: `user.name`, `users.0.email`, `metadata.tags`.

**Missing-path behavior:**

- `set` on a missing path **creates** intermediate maps and sets the value.
- `rename` / `delete` on a missing path return an error (no silent no-op).

## Example: transform a JSON file

```sh
# in.json
#   {"user": {"name": "bob", "email": "bob@x"}, "legacy": 1, "keep": 2}

# rules.yaml
#   rules:
#     - path: "user.name"
#       op: set
#       value: "alice"
#     - path: "user.email"
#       op: rename
#       to: "user.contact"
#     - path: "legacy"
#       op: delete

curl -s -X POST \
  -F "file=@in.json" \
  -F "rules=@rules.yaml" \
  http://localhost:1323/transform
```

Response body:

```json
{
  "keep": 2,
  "user": {
    "contact": "bob@x",
    "name": "alice"
  }
}
```

## Example: transform a YAML file

```sh
# in.yaml
#   user:
#     name: bob
#     email: bob@x
#   legacy: 1
#   keep: 2

curl -s -X POST \
  -F "file=@in.yaml" \
  -F "rules=@rules.yaml" \
  http://localhost:1323/transform
```

Response body:

```yaml
added: 42
keep: 2
user:
  contact: bob@x
  name: alice
```

## Example: transform with a jq query

Two ways to pass a jq expression.

**Inline (form field):** best for short, one-off queries.

```sh
curl -s -X POST \
  -F "file=@in.json" \
  -F 'jq={name: .user.name, contact: .user.email, region: "us-east-1"}' \
  http://localhost:1323/transform
```

**From a file (multipart file part):** best for multi-line queries.

```sh
# query.jq
#   {name: .user.name, contact: .user.email, region: "us-east-1"}

curl -s -X POST \
  -F "file=@in.json" \
  -F "jq=@query.jq" \
  http://localhost:1323/transform
```

Response body (the input is replaced by the constructed object):

```json
{
  "name": "alice",
  "contact": "bob@example.com",
  "region": "us-east-1"
}
```

## Example: rules and jq both supplied

```sh
curl -s -D - -X POST \
  -F "file=@in.json" \
  -F "rules=@rules.yaml" \
  -F "jq=@query.jq" \
  http://localhost:1323/transform
```

jq wins; the response headers include:

```
X-Warning: rules were ignored, jqQuery was used
```

## Limitations (MVP)

- Input format and output format are always the same. No JSON↔YAML conversion.
- `set` does not create arrays — arrays must already exist for element replacement.
- `delete` does not support removing elements from arrays (only from maps).
- Values are taken literally — no templating or environment substitution.
- jq queries that produce zero values are rejected (no implicit empty document).
- The whole document is loaded in memory; no streaming.

## Development

```sh
go vet ./...
go test ./...
```

## Project layout

```
src/
  server.go              # Echo entry point, route registration
  transform/             # engine (Apply), error sentinels, Document type
  rules/                 # Rule schema, Op enum, path resolver, loader
  formats/               # JSON/YAML parse and marshal, extension detection
  jq/                    # gojq adapter (Run query, input)
  handler/               # HTTP handler for POST /transform
```
