// Package handler exposes the transformation engine over HTTP.
package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/labstack/echo/v5"

	"o3o.ooo/file-transform/src/formats"
	"o3o.ooo/file-transform/src/jq"
	"o3o.ooo/file-transform/src/rules"
	"o3o.ooo/file-transform/src/transform"
)

// HeaderWarning is set on the response when both a `rules` part and a
// `jq` part are present and jq wins. Clients can use it to surface a
// hint to the user that the supplied rules were silently ignored.
const HeaderWarning = "X-Warning"

// warningRulesIgnored is the value of the X-Warning header when both
// `rules` and `jq` were supplied and jq was used.
const warningRulesIgnored = "rules were ignored, jqQuery was used"

// Register wires the transformation routes onto the given Echo app.
func Register(e *echo.Echo) {
	e.POST("/transform", Transform)
}

// Transform is the HTTP handler for POST /transform. It expects a
// multipart form with up to three parts:
//
//   - "file":  the input document (JSON or YAML; format detected from filename)
//   - "rules": a YAML rule file (see rules.Load)            (optional)
//   - "jq":    a jq expression executed by gojq             (optional)
//
// The `jq` value may be sent as either a multipart file part (curl
// `-F "jq=@query.jq"`) or a plain form field (curl `-F "jq=."`).
// If both forms are present, the form field wins.
//
// Exactly one of `rules` or `jq` should be supplied. If both are
// supplied, `jq` wins and the response carries the X-Warning header.
// If neither is supplied, the handler returns 400 with a clear message.
func Transform(c *echo.Context) error {
	// 1. Read the input file part.
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return errorJSON(c, http.StatusBadRequest, fmt.Sprintf("missing 'file' part: %v", err))
	}
	fileData, err := readPart(fileHeader, "file")
	if err != nil {
		return errorJSON(c, http.StatusInternalServerError, err.Error())
	}

	// 2. Detect input format.
	format, err := formats.Detect(fileHeader.Filename)
	if err != nil {
		return errorJSON(c, http.StatusBadRequest, err.Error())
	}

	// 3. Parse the input.
	doc, err := formats.Parse(format, fileData)
	if err != nil {
		return errorJSON(c, http.StatusBadRequest, fmt.Sprintf("parse input: %v", err))
	}

	// 4. Decide which transformation path to use.
	rulesPart, rulesErr := c.FormFile("rules")
	hasRules := rulesErr == nil && rulesPart != nil

	jqQuery, hasJq := readJQ(c)

	if !hasRules && !hasJq {
		return errorJSON(c, http.StatusBadRequest, "exactly one of 'rules' or 'jq' part is required")
	}

	out, status, errMsg := runTransform(doc, hasRules, rulesPart, hasJq, jqQuery)
	if errMsg != "" {
		return errorJSON(c, status, errMsg)
	}

	// 5. Marshal the output and write the response.
	outBytes, err := formats.Marshal(format, out)
	if err != nil {
		return errorJSON(c, http.StatusInternalServerError, fmt.Sprintf("marshal output: %v", err))
	}

	// Only signal that rules were ignored once we know the jq path
	// actually succeeded; otherwise the warning would accompany an error.
	if hasRules && hasJq {
		c.Response().Header().Set(HeaderWarning, warningRulesIgnored)
	}

	return c.Blob(http.StatusOK, format.ContentType(), outBytes)
}

// readJQ reads the `jq` value from the request, preferring a plain
// form field over a file part. Returns the query string and whether
// one was present. The two forms are equivalent; the form field wins
// when both are supplied so a user can override a query in a config
// file by passing an explicit one on the command line.
func readJQ(c *echo.Context) (string, bool) {
	if v := c.FormValue("jq"); v != "" {
		return v, true
	}
	jqPart, jqErr := c.FormFile("jq")
	if jqErr == nil && jqPart != nil {
		data, err := readPart(jqPart, "jq")
		if err == nil {
			return string(data), true
		}
	}
	return "", false
}

// runTransform dispatches to the rules or jq path. On any error it
// returns an empty document, the HTTP status, and an error message
// suitable for the JSON error body. On success all three are zero.
func runTransform(doc transform.Document, hasRules bool, rulesPart *multipart.FileHeader, hasJq bool, jqQuery string) (transform.Document, int, string) {
	if hasJq {
		out, err := jq.Run(jqQuery, doc)
		if err != nil {
			status := http.StatusBadRequest
			if !errors.Is(err, jq.ErrJq) {
				status = http.StatusInternalServerError
			}
			return nil, status, err.Error()
		}
		return out, 0, ""
	}

	// rules path
	rulesData, err := readPart(rulesPart, "rules")
	if err != nil {
		return nil, http.StatusInternalServerError, err.Error()
	}
	parsedRules, err := rules.Load(rulesData)
	if err != nil {
		return nil, http.StatusBadRequest, fmt.Sprintf("load rules: %v", err)
	}
	out, err := transform.Apply(doc, parsedRules)
	if err != nil {
		status := http.StatusInternalServerError
		switch {
		case errors.Is(err, transform.ErrPathNotFound),
			errors.Is(err, transform.ErrInvalidRule),
			errors.Is(err, transform.ErrFormatUnsupported):
			status = http.StatusBadRequest
		}
		return nil, status, err.Error()
	}
	return out, 0, ""
}

// readPart reads the body of a multipart file part into memory.
func readPart(h *multipart.FileHeader, name string) ([]byte, error) {
	f, err := h.Open()
	if err != nil {
		return nil, fmt.Errorf("open %s part: %w", name, err)
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("read %s part: %w", name, err)
	}
	return data, nil
}

// errorJSON writes a uniform {"error": "..."} body with the given status.
func errorJSON(c *echo.Context, status int, msg string) error {
	body, _ := json.Marshal(map[string]string{"error": msg})
	return c.Blob(status, "application/json", body)
}
