package proxyapi_test

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
	"go.yaml.in/yaml/v3"
)

type message struct {
	Content map[string]struct{ Schema map[string]any }
}

type operation struct {
	Responses   map[string]message
	RequestBody message `yaml:"requestBody"`
}

type contract struct {
	OpenAPI    string
	Paths      map[string]map[string]operation
	Components struct{ Schemas map[string]any }
}

func readContract(t *testing.T) contract {
	t.Helper()
	var doc contract
	raw, err := os.ReadFile("openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err = yaml.Unmarshal(raw, &doc); err != nil || !strings.HasPrefix(doc.OpenAPI, "3.1.") {
		t.Fatalf("expected OpenAPI 3.1: %v", err)
	}
	return doc
}

func (doc contract) resolve(t *testing.T, schema map[string]any) *jsonschema.Resolved {
	t.Helper()
	schema["$defs"] = doc.Components.Schemas
	raw, err := json.Marshal(schema)
	if err != nil {
		t.Fatal(err)
	}
	var root jsonschema.Schema
	if err = json.Unmarshal([]byte(strings.ReplaceAll(string(raw), "#/components/schemas/", "#/$defs/")), &root); err != nil {
		t.Fatal(err)
	}
	resolved, err := root.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}

// Validate an SSE event data payload against the endpoint's stream schema.
func (doc contract) validateEvent(t *testing.T, path, data string) {
	t.Helper()
	schema := doc.Paths[path]["get"].Responses["200"].Content["text/event-stream"].Schema
	if schema == nil {
		t.Fatalf("missing %s event contract", path)
	}
	var value any
	if json.Unmarshal([]byte(data), &value) != nil || doc.resolve(t, schema).Validate(value) != nil {
		t.Fatalf("%s event violates OpenAPI contract", path)
	}
}

// Resolve the OpenAPI components as local JSON Schema definitions. Never
// print the instance or the validator's error, which can include passwords.
func (doc contract) validate(t *testing.T, method, path string, body []byte, w *httptest.ResponseRecorder) {
	t.Helper()
	op := doc.Paths[path][strings.ToLower(method)]
	check := func(label string, m message, data []byte) {
		t.Helper()
		schema := m.Content["application/json"].Schema
		if schema == nil {
			t.Fatalf("missing %s %s %s contract", method, path, label)
		}
		var value any
		if json.Unmarshal(data, &value) != nil || doc.resolve(t, schema).Validate(value) != nil {
			t.Fatalf("%s %s %s violates OpenAPI contract", method, path, label)
		}
	}
	if w.Code < 400 && (method == "POST" || method == "PUT" || method == "DELETE" && len(bytes.TrimSpace(body)) > 0 && len(op.RequestBody.Content) > 0) {
		check("request", op.RequestBody, body)
	}
	status := strconv.Itoa(w.Code)
	if w.Header().Get("Content-Type") != "application/json" {
		t.Fatal("missing JSON content type")
	}
	check(status, op.Responses[status], w.Body.Bytes())
}
