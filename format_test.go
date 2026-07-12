package main

import (
	"strings"
	"testing"
)

func TestFormatCompactSingleResource(t *testing.T) {
	out := formatCompact(map[string]any{
		"deal": map[string]any{
			"id":         123,
			"issue_date": "2026-01-01",
			"details": []any{
				map[string]any{"amount": 1000, "tax_code": 1},
			},
		},
	}, 10)

	for _, want := range []string{"deal:", "id\t123", "issue_date\t2026-01-01", "details[0]"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
}

func TestFormatCompactTruncatesArray(t *testing.T) {
	out := formatCompact(map[string]any{
		"deals": []any{
			map[string]any{"id": 1, "name": "one"},
			map[string]any{"id": 2, "name": "two"},
			map[string]any{"id": 3, "name": "three"},
		},
		"meta": map[string]any{"total_count": 3},
	}, 2)

	if !strings.Contains(out, "deals: 2 of 3 items") || !strings.Contains(out, "... and 1 more") {
		t.Fatalf("unexpected compact output:\n%s", out)
	}
}

func TestDecodeJSONUseNumber(t *testing.T) {
	parsed, err := decodeJSONUseNumber([]byte(`{"id":3648662563}`))
	if err != nil {
		t.Fatal(err)
	}
	obj := parsed.(map[string]any)
	if got := displayScalar(obj["id"]); got != "3648662563" {
		t.Fatalf("displayScalar(json.Number) = %s", got)
	}
}
