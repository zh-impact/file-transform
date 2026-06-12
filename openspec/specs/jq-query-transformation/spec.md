# jq-query-transformation

## Purpose

Define the jq-based alternative transformation path. When the HTTP
request supplies a `jq` part (text field or multipart file part), the
engine runs the expression against the parsed document using
`github.com/itchyny/gojq` and uses the result as the new document.

When both `rules` and `jq` are supplied, jq wins and the response
carries an `X-Warning` header.

## Requirements

### Requirement: jq expression is parsed and executed
The system MUST accept a jq expression and execute it against the parsed document using `github.com/itchyny/gojq`. Parse errors and runtime errors MUST be returned as errors and surfaced to the caller as a 400 response in the HTTP handler.

#### Scenario: Identity on a JSON object
- **WHEN** the jq expression `.` is executed against the parsed document `{"a": 1}`
- **THEN** the result equals `{"a": 1}`

#### Scenario: Field projection
- **WHEN** the jq expression `.user.name` is executed against `{"user": {"name": "alice", "email": "a@x"}}`
- **THEN** the result equals `"alice"`

#### Scenario: Parse error
- **WHEN** the jq expression `.` followed by an unclosed bracket `[` is executed
- **THEN** the engine returns a non-nil error

### Requirement: jq result replaces the document
The system MUST use the jq output as the new document. A single output value is used as-is. Multiple output values are aggregated into a `[]any` of those values (in iteration order). A query that produces no output MUST return an error.

#### Scenario: Single value
- **WHEN** the jq expression `.version` returns the single value `42`
- **THEN** the result is the integer `42`

#### Scenario: Multiple values wrapped in an array
- **WHEN** the jq expression `.items[]` returns three values
- **THEN** the result is a `[]any` containing those three values in order

#### Scenario: Empty output is an error
- **WHEN** the jq expression `empty` is executed
- **THEN** the engine returns a non-nil error

### Requirement: jq path takes precedence over rules
The HTTP handler MUST accept both a `rules` part and a `jq` part. When both are supplied, the jq path MUST be used and the rules MUST be ignored. The handler MUST set the `X-Warning` response header to `rules were ignored, jqQuery was used` whenever both are supplied and jq is used.

The `jq` value MUST be accepted either as a multipart **file part** (named `jq`, content = the query string) or as a multipart **form field** (named `jq`, value = the query string). If both forms are present, the form field wins. The two forms are equivalent in every other respect.

#### Scenario: Only jq is supplied (file part)
- **WHEN** the request contains a `jq` file part and no `rules` part
- **THEN** the response is the result of running jq against the parsed document and the `X-Warning` header is absent

#### Scenario: Only jq is supplied (text field)
- **WHEN** the request contains a `jq` text field and no `rules` part
- **THEN** the response is the result of running jq against the parsed document and the `X-Warning` header is absent

#### Scenario: Both jq forms supplied, text field wins
- **WHEN** the request contains both a `jq` text field and a `jq` file part
- **THEN** the response is the result of running the **text field's** query against the parsed document

#### Scenario: Both are supplied, jq wins
- **WHEN** the request contains both a `rules` part and a `jq` part
- **THEN** the response body is the result of the jq path and the response carries `X-Warning: rules were ignored, jqQuery were used`

#### Scenario: Only rules is supplied
- **WHEN** the request contains a `rules` part and no `jq` part
- **THEN** the response is the result of the rules path and the `X-Warning` header is absent

#### Scenario: Neither is supplied
- **WHEN** the request contains neither a `rules` part nor a `jq` part
- **THEN** the handler returns 400 with a message stating that exactly one of `rules` or `jq` is required
