# Examples

Runnable usage examples for `file-transform`.

## Layout

```
examples/
├── README.md           ← you are here
├── user.json           ← JSON input
├── user-rules.yaml     ← rules for user.json
├── app.yaml            ← YAML input
├── app-rules.yaml      ← rules for app.yaml
├── query-redact.jq     ← a jq query that constructs a redacted object
├── query-promote.jq    ← a jq query that mutates app.yaml
└── library/
    └── main.go         ← calling the engine directly from Go
```

## 1. Library (Go)

The engine is just a Go function. No HTTP, no file I/O.

```sh
go run ./examples/library
```

```go
doc := map[string]any{"user": map[string]any{"name": "bob"}}
rs  := []rules.Rule{{Path: "user.name", Op: rules.OpSet, Value: "alice"}}
out, err := transform.Apply(doc, rs)
// out == map[string]any{"user": map[string]any{"name": "alice"}}
```

Round-trip to a stable text format with `formats.Marshal(formats.FormatJSON, out)`.

## 2. HTTP — JSON → JSON

```sh
go build -o bin/file-transform ./src
./bin/file-transform &     # listens on :1323

curl -s -X POST \
  -F "file=@examples/user.json" \
  -F "rules=@examples/user-rules.yaml" \
  http://localhost:1323/transform
```

Response (`Content-Type: application/json`):

```json
{
  "metadata": { "region": "us-east-1" },
  "settings": { "lang": "en-US", "theme": "dark" },
  "user": {
    "id": 42,
    "name": "alice",
    "contact": "bob@example.com",
    "roles": ["admin", "beta-tester"]
  }
}
```

The rules that produced this:

| rule | what it does |
|---|---|
| `set user.name = "alice"`                              | overwrite an existing value |
| `rename user.email → user.contact`                     | move a key |
| `delete legacy`                                        | remove a key |
| `set metadata.region = "us-east-1"`                    | create a missing intermediate map |
| `set user.roles.0 = "admin"`                           | replace an array element by index |

## 3. HTTP — YAML → YAML

```sh
curl -s -X POST \
  -F "file=@examples/app.yaml" \
  -F "rules=@examples/app-rules.yaml" \
  http://localhost:1323/transform
```

Response (`Content-Type: application/x-yaml`):

```yaml
app:
    enabled:
        - login
        - reports
        - legacy-export
    env: production
    name: my-service
    replicas: 3
    version: 1.2.3
deploy:
    timestamp: "2026-06-11T15:00:00Z"
```

## 4. jq — `jq` part

Two equivalent ways to pass a jq expression.

**Inline (form field):** best for short queries you don't want to save to a file.

```sh
curl -s -X POST \
  -F "file=@examples/user.json" \
  -F 'jq={name: .user.name, contact: .user.email, region: "us-east-1"}' \
  http://localhost:1323/transform
```

**From a file (multipart file part):** best for multi-line queries.

```sh
curl -s -X POST \
  -F "file=@examples/user.json" \
  -F "jq=@examples/query-redact.jq" \
  http://localhost:1323/transform
```

Response body:

```json
{
  "contact": "bob@example.com",
  "name": "bob",
  "region": "us-east-1"
}
```

Mutating in place:

```sh
curl -s -X POST \
  -F "file=@examples/app.yaml" \
  -F "jq=@examples/query-promote.jq" \
  http://localhost:1323/transform
```

Response body:

```yaml
app:
    env: production
    features:
        - login
        - reports
        - legacy-export
    name: my-service
    replicas: 5
    version: 1.2.3
```

## 5. `rules` and `jq` both supplied

```sh
curl -s -D - -X POST \
  -F "file=@examples/user.json" \
  -F "rules=@examples/user-rules.yaml" \
  -F "jq=@examples/query-redact.jq" \
  http://localhost:1323/transform
```

Response includes the warning header (jq wins):

```
X-Warning: rules were ignored, jqQuery was used
```

## 6. Common errors

| input                              | response status | body                                                       |
|------------------------------------|-----------------|------------------------------------------------------------|
| file with `.txt` extension         | 400             | `{"error":"formats: unsupported file extension: ..."}`     |
| rules with `op: explode`           | 400             | `{"error":"... invalid rule: rule 0: unknown op \"explode\""}` |
| `rename` on a path that doesn't exist | 400          | `{"error":"... path not found: rename: source ... not found"}` |
| neither `rules` nor `jq` part      | 400             | `{"error":"exactly one of 'rules' or 'jq' part is required"}` |
| jq parse error                     | 400             | `{"error":"jq: parse: ..."}`                                |
| jq empty output (`empty`)          | 400             | `{"error":"jq: query produced no values"}`                  |
| jq in both text field and file     | 200 (jq wins)   | text field's query is used                                  |
