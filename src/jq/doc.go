// Package jq provides a thin adapter around github.com/itchyny/gojq
// that returns a single in-memory value usable as a transform.Document.
//
// Unlike jq's stream-oriented CLI model — which produces 0..N values —
// the file-transform use case needs exactly one document. This package
// collapses the iterator model down to a single return value:
//
//   - a single output value is returned as-is
//   - multiple output values are wrapped in a []any (in iteration order)
//   - zero output values (e.g. `empty`) returns an error
//   - parse or runtime errors from gojq are returned wrapped in ErrJq
package jq

import (
	"errors"
	"fmt"

	"github.com/itchyny/gojq"
)

// ErrJq is the sentinel returned for any jq failure: parse error,
// compile error, runtime error, or empty output. Callers compare with
// errors.Is to map the failure to an appropriate HTTP status.
var ErrJq = errors.New("jq")

// Run parses query, compiles it, and executes it against input. See
// the package doc for the value-collapsing rules.
func Run(query string, input any) (any, error) {
	parsed, err := gojq.Parse(query)
	if err != nil {
		return nil, fmt.Errorf("%w: parse: %s", ErrJq, err)
	}
	code, err := gojq.Compile(parsed)
	if err != nil {
		return nil, fmt.Errorf("%w: compile: %s", ErrJq, err)
	}

	iter := code.Run(input)
	var values []any
	for {
		v, ok := iter.Next()
		if !ok {
			break
		}
		if jqErr, isErr := v.(error); isErr {
			return nil, fmt.Errorf("%w: runtime: %s", ErrJq, jqErr)
		}
		values = append(values, v)
	}

	switch len(values) {
	case 0:
		return nil, fmt.Errorf("%w: query produced no values", ErrJq)
	case 1:
		return values[0], nil
	default:
		return values, nil
	}
}
