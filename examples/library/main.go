// Package main demonstrates calling the transformation engine directly
// from Go code (no HTTP, no file I/O). Run with:
//
//   go run ./examples/library
package main

import (
	"fmt"
	"log"

	"o3o.ooo/file-transform/src/formats"
	"o3o.ooo/file-transform/src/rules"
	"o3o.ooo/file-transform/src/transform"
)

func main() {
	doc := map[string]any{
		"user": map[string]any{
			"name":  "bob",
			"email": "bob@x",
		},
		"legacy": 1,
	}

	rs := []rules.Rule{
		{Path: "user.name", Op: rules.OpSet, Value: "alice"},
		{Path: "user.email", Op: rules.OpRename, To: "user.contact"},
		{Path: "legacy", Op: rules.OpDelete},
		{Path: "metadata.region", Op: rules.OpSet, Value: "us-east-1"},
	}

	out, err := transform.Apply(doc, rs)
	if err != nil {
		log.Fatalf("apply: %v", err)
	}

	// Round-trip back to JSON for a stable, human-readable print.
	b, err := formats.Marshal(formats.FormatJSON, out)
	if err != nil {
		log.Fatalf("marshal: %v", err)
	}
	fmt.Println("--- library example output ---")
	fmt.Println(string(b))
}
