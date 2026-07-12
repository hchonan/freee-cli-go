package main

import (
	"strings"
	"testing"
)

func TestListEndpointsCases(t *testing.T) {
	t.Run("lists accounting endpoints grouped by resource", func(t *testing.T) {
		out := listEndpoints(accounting, "")
		for _, want := range []string{"RESOURCE", "OPERATIONS", "deals", "取引"} {
			if !strings.Contains(out, want) {
				t.Fatalf("output missing %q:\n%s", want, out)
			}
		}
	})

	t.Run("shows shorthand paths without api prefix", func(t *testing.T) {
		out := listEndpoints(accounting, "")
		for _, line := range strings.Split(out, "\n") {
			if strings.HasPrefix(line, "deals ") && strings.Contains(line, "/api/1/") {
				t.Fatalf("line should use shorthand path: %s", line)
			}
		}
	})

	t.Run("groups operations by path", func(t *testing.T) {
		out := listEndpoints(accounting, "")
		for _, line := range strings.Split(out, "\n") {
			if strings.HasPrefix(line, "deals ") {
				if !strings.Contains(line, "get(") || !strings.Contains(line, "post(") {
					t.Fatalf("deals line should include get and post: %s", line)
				}
				return
			}
		}
		t.Fatal("deals line not found")
	})

	t.Run("filters by keyword", func(t *testing.T) {
		out := listEndpoints(accounting, "deals")
		lines := strings.Split(strings.TrimSpace(out), "\n")
		if len(lines) >= 20 {
			t.Fatalf("filtered output too large: %d lines\n%s", len(lines), out)
		}
		for _, line := range lines {
			if !strings.Contains(line, "deals") && !strings.Contains(line, "RESOURCE") {
				t.Fatalf("unexpected filtered line: %s\n%s", line, out)
			}
		}
	})

	t.Run("returns no matches message", func(t *testing.T) {
		out := listEndpoints(accounting, "nonexistent_xyz")
		if !strings.Contains(out, "No endpoints matching") {
			t.Fatalf("no matches message missing:\n%s", out)
		}
	})
}
