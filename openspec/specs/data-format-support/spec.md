# data-format-support

## Purpose

Define how the transformation engine detects, parses, and serializes
the supported data formats (JSON and YAML).

Format is inferred from the input filename's extension; the output
format always matches the input format. The same in-memory document
shape is produced by both parsers so the engine is format-agnostic.

## Requirements

### Requirement: Format detection from filename
The system MUST detect a file's data format from its extension. Extensions `.json`, `.yaml`, and `.yml` MUST be recognized. Any other extension MUST cause a non-nil error from the loader.

#### Scenario: `.json` is detected as JSON
- **WHEN** the loader is given a filename ending in `.json`
- **THEN** the loader parses the contents as JSON and returns a `Document`

#### Scenario: `.yaml` and `.yml` are detected as YAML
- **WHEN** the loader is given a filename ending in `.yaml` or `.yml`
- **THEN** the loader parses the contents as YAML and returns a `Document`

#### Scenario: Unsupported extension is rejected
- **WHEN** the loader is given a filename with an extension other than `.json`, `.yaml`, or `.yml`
- **THEN** the loader returns a non-nil error

### Requirement: JSON parse and write round-trip
The system MUST parse a JSON document into the in-memory `Document` tree (maps, arrays, and scalars) and MUST serialize the same tree back into valid JSON.

#### Scenario: JSON object parses to map
- **WHEN** a JSON object `{"a": 1, "b": [true, null]}` is parsed
- **THEN** the resulting `Document` is a map with `a` equal to the integer `1` and `b` equal to an array containing a boolean and null

#### Scenario: JSON write round-trips
- **WHEN** a `Document` is serialized as JSON, then the output is parsed again
- **THEN** the re-parsed `Document` is structurally equal to the original

### Requirement: YAML parse and write round-trip
The system MUST parse a YAML document into the in-memory `Document` tree and MUST serialize the same tree back into valid YAML.

#### Scenario: YAML mapping parses to map
- **WHEN** a YAML mapping `a: 1\nb:\n  - 2\n  - 3` is parsed
- **THEN** the resulting `Document` is a map with `a` equal to the integer `1` and `b` equal to an array of two integers

#### Scenario: YAML write round-trips
- **WHEN** a `Document` is serialized as YAML, then the output is parsed again
- **THEN** the re-parsed `Document` is structurally equal to the original

### Requirement: Output format matches input format
The system MUST write the result back in the same format as the input. The output `Content-Type` MUST indicate the chosen format (`application/json` for JSON, `application/x-yaml` for YAML).

#### Scenario: JSON input yields JSON response
- **WHEN** a transform request is made with a `.json` input
- **THEN** the response body is valid JSON and the response `Content-Type` is `application/json`

#### Scenario: YAML input yields YAML response
- **WHEN** a transform request is made with a `.yaml` input
- **THEN** the response body is valid YAML and the response `Content-Type` is `application/x-yaml`
