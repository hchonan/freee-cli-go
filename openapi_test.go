package main

import "testing"

func TestLoadMinimalSchema(t *testing.T) {
	schema, err := loadMinimalSchema(accounting)
	if err != nil {
		t.Fatal(err)
	}
	if schema.Paths["/api/1/deals"].Get == nil {
		t.Fatal("GET /api/1/deals missing from minimal schema")
	}
}

func TestLoadFullSchema(t *testing.T) {
	schema, err := loadFullSchema(accounting)
	if err != nil {
		t.Fatal(err)
	}
	if asMap(schema["paths"])["/api/1/deals"] == nil {
		t.Fatal("/api/1/deals missing from full schema")
	}
}

func TestResolveSchemaPathCases(t *testing.T) {
	tests := []struct {
		name    string
		service apiType
		path    string
		want    string
	}{
		{name: "exact shorthand", service: accounting, path: "deals", want: "/api/1/deals"},
		{name: "exact full", service: accounting, path: "/api/1/deals", want: "/api/1/deals"},
		{name: "parameterized", service: accounting, path: "deals/123", want: "/api/1/deals/{id}"},
		{name: "unknown", service: accounting, path: "nonexistent", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveSchemaPath(tt.service, tt.path); got != tt.want {
				t.Fatalf("resolveSchemaPath(%s) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

func TestValidatePath(t *testing.T) {
	valid := validatePath(accounting, "GET", "deals")
	if !valid.Valid || valid.Operation == nil || valid.ActualPath != "/api/1/deals" {
		t.Fatalf("expected valid path, got %#v", valid)
	}

	invalid := validatePath(accounting, "PATCH", "deals")
	if invalid.Valid || invalid.Message == "" {
		t.Fatalf("expected invalid path, got %#v", invalid)
	}
}

func TestBaseURLOverride(t *testing.T) {
	t.Setenv("FREEE_API_BASE_URL_ACCOUNTING", "http://example.test/")
	if got := baseURL(accounting); got != "http://example.test" {
		t.Fatalf("baseURL override = %s", got)
	}
}
