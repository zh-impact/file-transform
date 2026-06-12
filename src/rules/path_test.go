package rules

import "testing"

func TestSplit(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", []string{""}},
		{"a", []string{"a"}},
		{"a.b", []string{"a", "b"}},
		{"users.0.email", []string{"users", "0", "email"}},
	}
	for _, c := range cases {
		got := Split(c.in)
		if len(got) != len(c.want) {
			t.Fatalf("Split(%q) = %v, want %v", c.in, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("Split(%q)[%d] = %q, want %q", c.in, i, got[i], c.want[i])
			}
		}
	}
}

func TestResolve(t *testing.T) {
	doc := map[string]any{
		"name": "alice",
		"user": map[string]any{
			"email": "a@x",
		},
		"users": []any{
			map[string]any{"email": "bob@x"},
			map[string]any{"email": "carol@x"},
		},
		"zero": map[string]any{"0": "string-key-zero"},
	}

	t.Run("top level map key", func(t *testing.T) {
		parent, key, ok := Resolve(doc, "name")
		if !ok {
			t.Fatal("expected ok=true")
		}
		m := parent.(map[string]any)
		if m[key.(string)] != "alice" {
			t.Fatalf("got %v, want alice", m[key.(string)])
		}
	})

	t.Run("nested map key", func(t *testing.T) {
		parent, key, ok := Resolve(doc, "user.email")
		if !ok {
			t.Fatal("expected ok=true")
		}
		m := parent.(map[string]any)
		if m[key.(string)] != "a@x" {
			t.Fatalf("got %v, want a@x", m[key.(string)])
		}
	})

	t.Run("array element by index", func(t *testing.T) {
		parent, key, ok := Resolve(doc, "users.0.email")
		if !ok {
			t.Fatal("expected ok=true")
		}
		m := parent.(map[string]any)
		if m[key.(string)] != "bob@x" {
			t.Fatalf("got %v, want bob@x", m[key.(string)])
		}
	})

	t.Run("deeply mixed", func(t *testing.T) {
		parent, key, ok := Resolve(doc, "users.1.email")
		if !ok {
			t.Fatal("expected ok=true")
		}
		m := parent.(map[string]any)
		if m[key.(string)] != "carol@x" {
			t.Fatalf("got %v, want carol@x", m[key.(string)])
		}
	})

	t.Run("missing path", func(t *testing.T) {
		_, _, ok := Resolve(doc, "user.missing")
		if ok {
			t.Fatal("expected ok=false")
		}
	})

	t.Run("missing top level", func(t *testing.T) {
		_, _, ok := Resolve(doc, "nope")
		if ok {
			t.Fatal("expected ok=false")
		}
	})

	t.Run("out of range index", func(t *testing.T) {
		_, _, ok := Resolve(doc, "users.99.email")
		if ok {
			t.Fatal("expected ok=false for out-of-range index")
		}
	})

	t.Run("non-numeric segment in array", func(t *testing.T) {
		_, _, ok := Resolve(doc, "users.first.email")
		if ok {
			t.Fatal("expected ok=false for non-numeric array segment")
		}
	})

	t.Run("string key that looks numeric", func(t *testing.T) {
		parent, key, ok := Resolve(doc, "zero.0")
		if !ok {
			t.Fatal("expected ok=true for map key '0'")
		}
		m := parent.(map[string]any)
		if m[key.(string)] != "string-key-zero" {
			t.Fatalf("got %v, want string-key-zero", m[key.(string)])
		}
	})
}
