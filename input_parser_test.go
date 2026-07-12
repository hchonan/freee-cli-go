package main

import (
	"reflect"
	"testing"
)

func TestParseAPIInputCases(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		methodOverride string
		want           apiInput
	}{
		{
			name: "query params",
			args: []string{"/api/1/deals", "company_id==123", "type==income"},
			want: apiInput{Path: "/api/1/deals", Query: map[string]string{"company_id": "123", "type": "income"}, Flags: []string{}, FilePaths: []string{}},
		},
		{
			name: "body string fields",
			args: []string{"/api/1/deals", "type=income", "issue_date=2025-01-01"},
			want: apiInput{Path: "/api/1/deals", Query: map[string]string{}, Body: map[string]any{"type": "income", "issue_date": "2025-01-01"}, Flags: []string{}, FilePaths: []string{}},
		},
		{
			name: "typed JSON fields",
			args: []string{"/api/1/deals", "amount:=5000", `details:=[{"tax_code":1}]`},
			want: apiInput{Path: "/api/1/deals", Query: map[string]string{}, Body: map[string]any{"amount": float64(5000), "details": []any{map[string]any{"tax_code": float64(1)}}}, Flags: []string{}, FilePaths: []string{}},
		},
		{
			name: "full JSON body",
			args: []string{"/api/1/deals", "-d", `{"type":"income"}`},
			want: apiInput{Path: "/api/1/deals", Query: map[string]string{}, Body: map[string]any{"type": "income"}, Flags: []string{}, FilePaths: []string{}},
		},
		{
			name: "method override",
			args: []string{"/api/1/deals/1", "-X", "DELETE"},
			want: apiInput{Path: "/api/1/deals/1", Method: "DELETE", Query: map[string]string{}, Flags: []string{}, FilePaths: []string{}},
		},
		{
			name: "lowercase method override",
			args: []string{"/api/1/deals/1", "-X", "delete"},
			want: apiInput{Path: "/api/1/deals/1", Method: "DELETE", Query: map[string]string{}, Flags: []string{}, FilePaths: []string{}},
		},
		{
			name: "single flag",
			args: []string{"/api/1/deals", "--help"},
			want: apiInput{Path: "/api/1/deals", Query: map[string]string{}, Flags: []string{"--help"}, FilePaths: []string{}},
		},
		{
			name: "multiple flags",
			args: []string{"/api/1/deals", "--help", "--response"},
			want: apiInput{Path: "/api/1/deals", Query: map[string]string{}, Flags: []string{"--help", "--response"}, FilePaths: []string{}},
		},
		{
			name: "mixed query and body",
			args: []string{"/api/1/deals", "company_id==123", "type=income", "amount:=5000"},
			want: apiInput{Path: "/api/1/deals", Query: map[string]string{"company_id": "123"}, Body: map[string]any{"type": "income", "amount": float64(5000)}, Flags: []string{}, FilePaths: []string{}},
		},
		{
			name: "empty args",
			args: nil,
			want: apiInput{Query: map[string]string{}, Flags: []string{}, FilePaths: []string{}},
		},
		{
			name: "json body with query",
			args: []string{"/api/1/deals", "company_id==123", "-d", `{"type":"income"}`},
			want: apiInput{Path: "/api/1/deals", Query: map[string]string{"company_id": "123"}, Body: map[string]any{"type": "income"}, Flags: []string{}, FilePaths: []string{}},
		},
		{
			name:           "method override default",
			args:           []string{"/api/1/deals"},
			methodOverride: "GET",
			want:           apiInput{Path: "/api/1/deals", Method: "GET", Query: map[string]string{}, Flags: []string{}, FilePaths: []string{}},
		},
		{
			name:           "explicit method takes precedence",
			args:           []string{"/api/1/deals/123", "-X", "DELETE"},
			methodOverride: "GET",
			want:           apiInput{Path: "/api/1/deals/123", Method: "DELETE", Query: map[string]string{}, Flags: []string{}, FilePaths: []string{}},
		},
		{
			name:           "empty args with method override",
			args:           nil,
			methodOverride: "POST",
			want:           apiInput{Method: "POST", Query: map[string]string{}, Flags: []string{}, FilePaths: []string{}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseAPIInput(tt.args, tt.methodOverride)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("parseAPIInput() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseAPIInputDeepBracketNotation(t *testing.T) {
	got, err := parseAPIInput([]string{
		"/api/1/deals",
		"details[0][account_items][0][id]=1",
		"details[0][account_items][0][amount]=1000",
	}, "")
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]any{
		"details": []any{
			map[string]any{
				"account_items": []any{
					map[string]any{"id": "1", "amount": "1000"},
				},
			},
		},
	}
	if !reflect.DeepEqual(got.Body, want) {
		t.Fatalf("body = %#v, want %#v", got.Body, want)
	}
}

func TestParseAPIInputInvalidJSONField(t *testing.T) {
	if _, err := parseAPIInput([]string{"/api/1/deals", "amount:={bad"}, ""); err == nil {
		t.Fatal("expected invalid JSON error")
	}
}
