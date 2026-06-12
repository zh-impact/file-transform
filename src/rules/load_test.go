package rules

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_Valid(t *testing.T) {
	yamlData := []byte(`
rules:
  - path: "user.name"
    op: set
    value: "alice"
  - path: "user.email"
    op: rename
    to: "user.contact"
  - path: "legacy"
    op: delete
`)
	rules, err := Load(yamlData)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(rules) != 3 {
		t.Fatalf("got %d rules, want 3", len(rules))
	}
	if rules[0].Op != OpSet {
		t.Errorf("rule 0 op = %q, want set", rules[0].Op)
	}
	if rules[0].Value != "alice" {
		t.Errorf("rule 0 value = %v, want alice", rules[0].Value)
	}
	if rules[1].Op != OpRename || rules[1].To != "user.contact" {
		t.Errorf("rule 1: %+v", rules[1])
	}
	if rules[2].Op != OpDelete {
		t.Errorf("rule 2 op = %q, want delete", rules[2].Op)
	}
}

func TestLoad_UnknownOp(t *testing.T) {
	yamlData := []byte(`
rules:
  - path: "x"
    op: explode
`)
	_, err := Load(yamlData)
	if err == nil {
		t.Fatal("expected error for unknown op")
	}
	if !errors.Is(err, ErrInvalidRule) {
		t.Fatalf("expected ErrInvalidRule, got %v", err)
	}
}

func TestLoad_SetMissingValue(t *testing.T) {
	yamlData := []byte(`
rules:
  - path: "x"
    op: set
`)
	_, err := Load(yamlData)
	if err == nil {
		t.Fatal("expected error for set with no value")
	}
	if !errors.Is(err, ErrInvalidRule) {
		t.Fatalf("expected ErrInvalidRule, got %v", err)
	}
}

func TestLoad_RenameMissingTo(t *testing.T) {
	yamlData := []byte(`
rules:
  - path: "x"
    op: rename
`)
	_, err := Load(yamlData)
	if err == nil {
		t.Fatal("expected error for rename with no 'to'")
	}
	if !errors.Is(err, ErrInvalidRule) {
		t.Fatalf("expected ErrInvalidRule, got %v", err)
	}
}

func TestLoad_EmptyPath(t *testing.T) {
	yamlData := []byte(`
rules:
  - path: ""
    op: delete
`)
	_, err := Load(yamlData)
	if err == nil {
		t.Fatal("expected error for empty path")
	}
	if !errors.Is(err, ErrInvalidRule) {
		t.Fatalf("expected ErrInvalidRule, got %v", err)
	}
}

func TestLoad_MalformedYAML(t *testing.T) {
	yamlData := []byte("rules: [unclosed")
	_, err := Load(yamlData)
	if err == nil {
		t.Fatal("expected error for malformed YAML")
	}
	// Should NOT be ErrInvalidRule; it's a parse error.
	if errors.Is(err, ErrInvalidRule) {
		t.Fatalf("malformed YAML should not be ErrInvalidRule, got %v", err)
	}
}

func TestLoad_EmptyDocument(t *testing.T) {
	rules, err := Load([]byte(""))
	if err != nil {
		t.Fatalf("Load(empty): %v", err)
	}
	if len(rules) != 0 {
		t.Fatalf("expected 0 rules, got %d", len(rules))
	}
}

func TestLoadFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rules.yaml")
	content := []byte(`
rules:
  - path: "a"
    op: set
    value: 1
`)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d rules, want 1", len(got))
	}
}

func TestLoadFile_NotFound(t *testing.T) {
	_, err := LoadFile("/nonexistent/path/rules.yaml")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}
