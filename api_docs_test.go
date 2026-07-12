package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestGenerateMethodList(t *testing.T) {
	t.Run("shows endpoint summary and available methods", func(t *testing.T) {
		out := generateMethodList(accounting, "/api/1/deals")
		for _, want := range []string{"/api/1/deals", "GET", "POST"} {
			if !strings.Contains(out, want) {
				t.Fatalf("output missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("shows parameterized paths", func(t *testing.T) {
		out := generateMethodList(accounting, "/api/1/deals/123")
		if !strings.Contains(out, "/api/1/deals/{id}") {
			t.Fatalf("parameterized path missing:\n%s", out)
		}
	})

	t.Run("returns error for unknown path", func(t *testing.T) {
		out := generateMethodList(accounting, "/api/1/nonexistent")
		if !strings.Contains(out, "見つかりません") {
			t.Fatalf("unknown path message missing:\n%s", out)
		}
	})

	t.Run("shows CLI-style hints", func(t *testing.T) {
		out := generateMethodList(accounting, "/api/1/deals")
		if !strings.Contains(out, "freee accounting get") || !strings.Contains(out, "--help") {
			t.Fatalf("CLI hints missing:\n%s", out)
		}
	})
}

func TestGenerateDocs(t *testing.T) {
	t.Run("generates docs with parameters", func(t *testing.T) {
		out := generateDocs(accounting, "/api/1/deals", "GET", false)
		for _, want := range []string{"company_id", "Parameters:", "Examples:"} {
			if !strings.Contains(out, want) {
				t.Fatalf("output missing %q:\n%s", want, out)
			}
		}
		if !strings.Contains(out, "company_id (必須)") {
			t.Fatalf("company_id should be rendered as required:\n%s", out)
		}
		if strings.Contains(out, "Responses:") {
			t.Fatalf("responses should be omitted by default:\n%s", out)
		}
	})

	t.Run("generates docs for POST request body", func(t *testing.T) {
		out := generateDocs(accounting, "/api/1/deals", "POST", false)
		for _, want := range []string{"Request Body:", "issue_date"} {
			if !strings.Contains(out, want) {
				t.Fatalf("output missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("includes responses when requested", func(t *testing.T) {
		out := generateDocs(accounting, "/api/1/deals", "GET", true)
		if !strings.Contains(out, "Responses:") {
			t.Fatalf("responses missing:\n%s", out)
		}
	})

	t.Run("resolves parameterized paths", func(t *testing.T) {
		out := generateDocs(accounting, "/api/1/deals/123", "GET", false)
		if !strings.Contains(out, "/api/1/deals/{id}") {
			t.Fatalf("parameterized docs missing:\n%s", out)
		}
	})

	t.Run("returns error for unknown path", func(t *testing.T) {
		out := generateDocs(accounting, "/api/1/nonexistent", "GET", false)
		if !strings.Contains(out, "見つかりません") {
			t.Fatalf("unknown path message missing:\n%s", out)
		}
	})

	t.Run("returns error for invalid method", func(t *testing.T) {
		out := generateDocs(accounting, "/api/1/deals", "PATCH", false)
		if !strings.Contains(out, "見つかりません") {
			t.Fatalf("invalid method message missing:\n%s", out)
		}
	})
}

func TestGenerateSpec(t *testing.T) {
	t.Run("returns raw OpenAPI JSON fragment", func(t *testing.T) {
		out := generateSpec(accounting, "/api/1/deals")
		var parsed map[string]any
		if err := json.Unmarshal([]byte(out), &parsed); err != nil {
			t.Fatalf("spec should be JSON: %v\n%s", err, out)
		}
		if parsed["get"] == nil {
			t.Fatalf("get operation missing: %#v", parsed)
		}
	})

	t.Run("resolves parameterized paths", func(t *testing.T) {
		out := generateSpec(accounting, "/api/1/deals/123")
		var parsed map[string]any
		if err := json.Unmarshal([]byte(out), &parsed); err != nil {
			t.Fatalf("spec should be JSON: %v\n%s", err, out)
		}
		if parsed["get"] == nil {
			t.Fatalf("get operation missing: %#v", parsed)
		}
	})

	t.Run("returns message for unknown path", func(t *testing.T) {
		out := generateSpec(accounting, "/api/1/nonexistent")
		if !strings.Contains(out, "見つかりません") {
			t.Fatalf("unknown path message missing:\n%s", out)
		}
	})
}
