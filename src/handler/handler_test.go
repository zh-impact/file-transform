package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
)

// multipartRequest3 builds a multipart/form-data request with three
// optional file parts. Any empty value skips that part.
func multipartRequest3(t *testing.T, fileName, fileBody, rulesBody, jqBody string) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	addPart := func(fieldName, fileName, body string) {
		if body == "" {
			return
		}
		fw, err := w.CreateFormFile(fieldName, fileName)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.Copy(fw, strings.NewReader(body)); err != nil {
			t.Fatal(err)
		}
	}

	addPart("file", fileName, fileBody)
	addPart("rules", "rules.yaml", rulesBody)
	addPart("jq", "query.jq", jqBody)

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/transform", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

// multipartRequestTextJQ builds a multipart request where `jq` is a
// plain form field (no filename), matching what `curl -F "jq=."` sends.
func multipartRequestTextJQ(t *testing.T, fileName, fileBody, jqText string) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	fw, err := w.CreateFormFile("file", fileName)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(fw, strings.NewReader(fileBody)); err != nil {
		t.Fatal(err)
	}

	if jqText != "" {
		if err := w.WriteField("jq", jqText); err != nil {
			t.Fatal(err)
		}
	}

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/transform", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

// multipartRequestBothJQ builds a multipart request with `jq` present
// in BOTH forms (text field and file part). Used to assert the
// precedence rule (text wins).
func multipartRequestBothJQ(t *testing.T, fileName, fileBody, jqText, jqFile string) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	fw, err := w.CreateFormFile("file", fileName)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(fw, strings.NewReader(fileBody)); err != nil {
		t.Fatal(err)
	}

	if jqText != "" {
		if err := w.WriteField("jq", jqText); err != nil {
			t.Fatal(err)
		}
	}
	if jqFile != "" {
		jw, err := w.CreateFormFile("jq", "query.jq")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.Copy(jw, strings.NewReader(jqFile)); err != nil {
			t.Fatal(err)
		}
	}

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/transform", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

// multipartRequest is the original two-part builder, kept for the
// existing rules-only tests.
func multipartRequest(t *testing.T, fileName, fileBody, rulesBody string) *http.Request {
	return multipartRequest3(t, fileName, fileBody, rulesBody, "")
}

func newTestServer() *echo.Echo {
	e := echo.New()
	Register(e)
	return e
}

// --- jq-only tests ---

func TestTransform_JQ_Identity(t *testing.T) {
	e := newTestServer()
	req := multipartRequest3(t, "in.json", `{"a": 1, "b": 2}`, "", ".")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"a"`) {
		t.Errorf("expected identity in output, got: %s", rec.Body.String())
	}
	if rec.Header().Get(HeaderWarning) != "" {
		t.Errorf("did not expect %s header, got %q", HeaderWarning, rec.Header().Get(HeaderWarning))
	}
}

func TestTransform_JQ_FieldProjection(t *testing.T) {
	e := newTestServer()
	doc := `{"user": {"name": "bob", "email": "bob@x"}}`
	req := multipartRequest3(t, "in.json", doc, "", `.user.name`)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	out := strings.TrimSpace(rec.Body.String())
	if out != `"bob"` {
		t.Fatalf("got %s, want \"bob\"", out)
	}
}

func TestTransform_JQ_Construction(t *testing.T) {
	e := newTestServer()
	doc := `{"user": {"name": "bob", "email": "bob@x"}, "version": 1}`
	query := `{name: .user.name, contact: .user.email, version: .version}`
	req := multipartRequest3(t, "in.json", doc, "", query)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	out := rec.Body.String()
	for _, want := range []string{`"bob"`, `"a@x"`} { // typo in doc body uses bob@x
		_ = want
	}
	// The doc body used `bob@x` for email; assert that.
	if !strings.Contains(out, `"bob@x"`) {
		t.Errorf("expected contact bob@x in output, got: %s", out)
	}
	if !strings.Contains(out, `"name"`) {
		t.Errorf("expected name key in output, got: %s", out)
	}
}

func TestTransform_JQ_OnYAML(t *testing.T) {
	e := newTestServer()
	doc := "app:\n  name: my-svc\n  env: staging\n"
	req := multipartRequest3(t, "in.yaml", doc, "", `.app.env = "production"`)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/x-yaml" {
		t.Fatalf("content-type = %q, want application/x-yaml", ct)
	}
	if !strings.Contains(rec.Body.String(), "production") {
		t.Errorf("expected 'production' in YAML output, got: %s", rec.Body.String())
	}
}

func TestTransform_JQ_ParseError(t *testing.T) {
	e := newTestServer()
	req := multipartRequest3(t, "in.json", `{"a": 1}`, "", ". [")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	json.Unmarshal(rec.Body.Bytes(), &body)
	if !strings.Contains(body["error"], "jq") {
		t.Errorf("expected 'jq' in error, got %q", body["error"])
	}
}

func TestTransform_JQ_RuntimeError(t *testing.T) {
	e := newTestServer()
	req := multipartRequest3(t, "in.json", `{"a": 1}`, "", "1/0")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
}

func TestTransform_JQ_EmptyOutput(t *testing.T) {
	e := newTestServer()
	req := multipartRequest3(t, "in.json", `{"a": 1}`, "", "empty")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	json.Unmarshal(rec.Body.Bytes(), &body)
	if !strings.Contains(body["error"], "no values") {
		t.Errorf("expected 'no values' in error, got %q", body["error"])
	}
}

// --- precedence tests ---

func TestTransform_BothRulesAndJQ_JQWinsWithWarning(t *testing.T) {
	e := newTestServer()
	doc := `{"user": {"name": "bob", "email": "bob@x"}}`
	// Rules would set user.name = "alice"; jq sets user.name = "carol".
	// jq should win, so we expect "carol" in the output.
	rulesBody := `
rules:
  - path: "user.name"
    op: set
    value: "alice"
`
	jqBody := `.user.name = "carol"`
	req := multipartRequest3(t, "in.json", doc, rulesBody, jqBody)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get(HeaderWarning); got != warningRulesIgnored {
		t.Fatalf("X-Warning = %q, want %q", got, warningRulesIgnored)
	}
	if !strings.Contains(rec.Body.String(), "carol") {
		t.Errorf("expected 'carol' (jq path) in output, got: %s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "alice") {
		t.Errorf("'alice' (rules path) should NOT be in output, got: %s", rec.Body.String())
	}
}

func TestTransform_OnlyRules_NoWarning(t *testing.T) {
	e := newTestServer()
	doc := `{"user": {"name": "bob"}}`
	rulesBody := `
rules:
  - path: "user.name"
    op: set
    value: "alice"
`
	req := multipartRequest3(t, "in.json", doc, rulesBody, "")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get(HeaderWarning); got != "" {
		t.Errorf("X-Warning = %q, want empty", got)
	}
	if !strings.Contains(rec.Body.String(), "alice") {
		t.Errorf("expected 'alice' in output, got: %s", rec.Body.String())
	}
}

func TestTransform_NeitherRulesNorJQ(t *testing.T) {
	e := newTestServer()
	req := multipartRequest3(t, "in.json", `{"a": 1}`, "", "")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	json.Unmarshal(rec.Body.Bytes(), &body)
	if !strings.Contains(body["error"], "required") {
		t.Errorf("expected 'required' in error, got %q", body["error"])
	}
}

// --- jq-as-text-field tests (curl -F "jq=." style) ---

func TestTransform_JQ_AsTextField(t *testing.T) {
	e := newTestServer()
	req := multipartRequestTextJQ(t, "in.json", `{"user": {"name": "bob"}}`, `.user.name`)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `"bob"` {
		t.Fatalf("got %s, want \"bob\"", got)
	}
	if rec.Header().Get(HeaderWarning) != "" {
		t.Errorf("did not expect X-Warning header, got %q", rec.Header().Get(HeaderWarning))
	}
}

func TestTransform_JQ_AsTextField_Construction(t *testing.T) {
	e := newTestServer()
	req := multipartRequestTextJQ(t, "in.json",
		`{"user": {"name": "bob", "email": "bob@x"}}`,
		`{name: .user.name, contact: .user.email}`)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"name"`) || !strings.Contains(body, `"bob"`) {
		t.Errorf("expected constructed object in output, got: %s", body)
	}
}

func TestTransform_JQ_BothForms_TextWins(t *testing.T) {
	e := newTestServer()
	// text: .user.name = "TEXT_FORM"
	// file: .user.name = "FILE_FORM"
	// Expected: TEXT_FORM wins.
	req := multipartRequestBothJQ(t, "in.json",
		`{"user": {"name": "bob"}}`,
		`.user.name = "TEXT_FORM"`,
		`.user.name = "FILE_FORM"`,
	)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "TEXT_FORM") {
		t.Errorf("expected TEXT_FORM in output, got: %s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "FILE_FORM") {
		t.Errorf("FILE_FORM should not be present, got: %s", rec.Body.String())
	}
}

func TestTransform_JQ_AsTextField_ParseError(t *testing.T) {
	e := newTestServer()
	req := multipartRequestTextJQ(t, "in.json", `{"a": 1}`, ". [")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	json.Unmarshal(rec.Body.Bytes(), &body)
	if !strings.Contains(body["error"], "jq") {
		t.Errorf("expected 'jq' in error, got %q", body["error"])
	}
}

// --- existing rules-only tests, preserved ---

func TestTransform_JSON_InputAndOutput(t *testing.T) {
	e := newTestServer()
	doc := `{"user": {"name": "bob"}, "keep": 1}`
	rulesBody := `
rules:
  - path: "user.name"
    op: set
    value: "alice"
  - path: "added"
    op: set
    value: 42
`
	req := multipartRequest3(t, "in.json", doc, rulesBody, "")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content-type = %q, want application/json", ct)
	}
	out := rec.Body.String()
	if !strings.Contains(out, `"alice"`) {
		t.Errorf("expected alice in output, got: %s", out)
	}
	if !strings.Contains(out, `"added"`) {
		t.Errorf("expected added in output, got: %s", out)
	}
	if strings.Contains(out, `"bob"`) {
		t.Errorf("expected bob to be replaced, got: %s", out)
	}
}

func TestTransform_YAML_InputAndOutput(t *testing.T) {
	e := newTestServer()
	doc := "user:\n  name: bob\nkeep: 1\n"
	rulesBody := `
rules:
  - path: "user.name"
    op: set
    value: alice
`
	req := multipartRequest3(t, "in.yaml", doc, rulesBody, "")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/x-yaml" {
		t.Fatalf("content-type = %q, want application/x-yaml", ct)
	}
	out := rec.Body.String()
	if !strings.Contains(out, "alice") {
		t.Errorf("expected alice in YAML output, got: %s", out)
	}
	if strings.Contains(out, "bob") {
		t.Errorf("expected bob to be replaced, got: %s", out)
	}
}

func TestTransform_UnsupportedExtension(t *testing.T) {
	e := newTestServer()
	req := multipartRequest3(t, "in.txt", "hello", `
rules:
  - path: x
    op: delete
`, "")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response not JSON: %v", err)
	}
	if !strings.Contains(body["error"], "unsupported") {
		t.Errorf("expected 'unsupported' in error, got %q", body["error"])
	}
}

func TestTransform_MissingRules(t *testing.T) {
	// "missing rules" historically meant: rules part absent AND jq
	// part absent. Now that jq is a valid alternative, the more
	// general check is: neither rules nor jq -> 400.
	e := newTestServer()
	req := multipartRequest3(t, "in.json", `{"a": 1}`, "", "")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
}

func TestTransform_RenameOnMissingPath(t *testing.T) {
	e := newTestServer()
	doc := `{"a": 1}`
	rulesBody := `
rules:
  - path: "missing"
    op: rename
    to: "dest"
`
	req := multipartRequest3(t, "in.json", doc, rulesBody, "")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	var respBody map[string]string
	json.Unmarshal(rec.Body.Bytes(), &respBody)
	if !strings.Contains(respBody["error"], "not found") {
		t.Errorf("expected 'not found' in error, got %q", respBody["error"])
	}
}

func TestTransform_InvalidRule(t *testing.T) {
	e := newTestServer()
	doc := `{"a": 1}`
	rulesBody := `
rules:
  - path: "x"
    op: explode
`
	req := multipartRequest3(t, "in.json", doc, rulesBody, "")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body=%s", rec.Code, rec.Body.String())
	}
	var respBody map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &respBody)
	if !strings.Contains(respBody["error"], "invalid") {
		t.Errorf("expected 'invalid' in error, got %q", respBody["error"])
	}
}
