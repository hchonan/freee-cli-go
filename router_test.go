package main

import (
	"reflect"
	"testing"
)

func TestParseCommand(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want parsedCommand
	}{
		{name: "auth login", args: []string{"auth", "login"}, want: parsedCommand{Group: "auth", Command: "login", Args: []string{}}},
		{name: "accounting ls", args: []string{"accounting", "ls"}, want: parsedCommand{Group: "accounting", Command: "ls", Args: []string{}}},
		{name: "api path help", args: []string{"accounting", "/api/1/deals", "--help"}, want: parsedCommand{Group: "accounting", Command: "api", Args: []string{"/api/1/deals", "--help"}}},
		{name: "api path query", args: []string{"accounting", "/api/1/deals", "company_id==123"}, want: parsedCommand{Group: "accounting", Command: "api", Args: []string{"/api/1/deals", "company_id==123"}}},
		{name: "company set", args: []string{"company", "set", "12345"}, want: parsedCommand{Group: "company", Command: "set", Args: []string{"12345"}}},
		{name: "no args", args: nil, want: parsedCommand{Group: "help", Command: "help"}},
		{name: "bare auth", args: []string{"auth"}, want: parsedCommand{Group: "auth", Command: "auth"}},
		{name: "bare accounting", args: []string{"accounting"}, want: parsedCommand{Group: "accounting", Command: "ls"}},
		{name: "bare hr", args: []string{"hr"}, want: parsedCommand{Group: "hr", Command: "ls"}},
		{name: "bare invoice", args: []string{"invoice"}, want: parsedCommand{Group: "invoice", Command: "ls"}},
		{name: "bare pm", args: []string{"pm"}, want: parsedCommand{Group: "pm", Command: "ls"}},
		{name: "bare sm", args: []string{"sm"}, want: parsedCommand{Group: "sm", Command: "ls"}},
		{name: "hr path", args: []string{"hr", "/api/1/employees"}, want: parsedCommand{Group: "hr", Command: "api", Args: []string{"/api/1/employees"}}},
		{name: "get method", args: []string{"accounting", "get", "deals"}, want: parsedCommand{Group: "accounting", Command: "api", Method: "GET", Args: []string{"deals"}}},
		{name: "post method", args: []string{"accounting", "post", "deals", "type=expense"}, want: parsedCommand{Group: "accounting", Command: "api", Method: "POST", Args: []string{"deals", "type=expense"}}},
		{name: "delete method", args: []string{"accounting", "delete", "deals/123"}, want: parsedCommand{Group: "accounting", Command: "api", Method: "DELETE", Args: []string{"deals/123"}}},
		{name: "put method", args: []string{"accounting", "put", "deals/123", "-d", "{}"}, want: parsedCommand{Group: "accounting", Command: "api", Method: "PUT", Args: []string{"deals/123", "-d", "{}"}}},
		{name: "patch method", args: []string{"sm", "patch", "businesses/123"}, want: parsedCommand{Group: "sm", Command: "api", Method: "PATCH", Args: []string{"businesses/123"}}},
		{name: "legacy docs", args: []string{"accounting", "docs", "deals"}, want: parsedCommand{Group: "accounting", Command: "api", Args: []string{"docs", "deals"}}},
		{name: "bare path", args: []string{"accounting", "deals"}, want: parsedCommand{Group: "accounting", Command: "api", Args: []string{"deals"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseCommand(tt.args); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("parseCommand(%v) = %#v, want %#v", tt.args, got, tt.want)
			}
		})
	}
}
