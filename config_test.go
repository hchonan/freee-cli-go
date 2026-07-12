package main

import (
	"path/filepath"
	"testing"
)

func TestParsePort(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		fallback int
		want     int
	}{
		{name: "empty", value: "", fallback: defaultCallbackPort, want: defaultCallbackPort},
		{name: "valid", value: "8080", fallback: defaultCallbackPort, want: 8080},
		{name: "min", value: "1", fallback: defaultCallbackPort, want: 1},
		{name: "max", value: "65535", fallback: defaultCallbackPort, want: 65535},
		{name: "not number", value: "not-a-number", fallback: defaultCallbackPort, want: defaultCallbackPort},
		{name: "zero", value: "0", fallback: defaultCallbackPort, want: defaultCallbackPort},
		{name: "negative", value: "-1", fallback: defaultCallbackPort, want: defaultCallbackPort},
		{name: "too large", value: "70000", fallback: defaultCallbackPort, want: defaultCallbackPort},
		{name: "float", value: "3000.5", fallback: defaultCallbackPort, want: defaultCallbackPort},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parsePort(tt.value, tt.fallback); got != tt.want {
				t.Fatalf("parsePort(%q) = %d, want %d", tt.value, got, tt.want)
			}
		})
	}
}

func TestLoadConfigFromEnv(t *testing.T) {
	withTempConfig(t)
	t.Setenv("FREEE_CLIENT_ID", "test-id")
	t.Setenv("FREEE_CLIENT_SECRET", "test-secret")
	t.Setenv("FREEE_CALLBACK_PORT", "8080")

	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Freee.ClientID != "test-id" || cfg.Freee.ClientSecret != "test-secret" {
		t.Fatalf("unexpected credentials: %#v", cfg.Freee)
	}
	if cfg.OAuth.CallbackPort != 8080 {
		t.Fatalf("callback port = %d, want 8080", cfg.OAuth.CallbackPort)
	}
	if cfg.OAuth.RedirectURI != "http://127.0.0.1:8080/callback" {
		t.Fatalf("redirect URI = %s", cfg.OAuth.RedirectURI)
	}
	if cfg.OAuth.AuthorizationEndpoint != "https://accounts.secure.freee.co.jp/public_api/authorize" {
		t.Fatalf("authorization endpoint = %s", cfg.OAuth.AuthorizationEndpoint)
	}
	if cfg.OAuth.TokenEndpoint != "https://accounts.secure.freee.co.jp/public_api/token" {
		t.Fatalf("token endpoint = %s", cfg.OAuth.TokenEndpoint)
	}
	if cfg.OAuth.Scope != "read write" {
		t.Fatalf("scope = %s", cfg.OAuth.Scope)
	}
}

func TestLoadConfigRejectsPartialEnv(t *testing.T) {
	t.Run("client id only", func(t *testing.T) {
		withTempConfig(t)
		t.Setenv("FREEE_CLIENT_ID", "test-id")
		unsetEnv(t, "FREEE_CLIENT_SECRET")

		if _, err := loadConfig(); err == nil {
			t.Fatal("expected partial env error")
		}
	})

	t.Run("client secret only", func(t *testing.T) {
		withTempConfig(t)
		unsetEnv(t, "FREEE_CLIENT_ID")
		t.Setenv("FREEE_CLIENT_SECRET", "test-secret")

		if _, err := loadConfig(); err == nil {
			t.Fatal("expected partial env error")
		}
	})
}

func TestLoadFullConfigCreatesDefault(t *testing.T) {
	dir := withTempConfig(t)

	cfg, err := loadFullConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DefaultCompanyID != "0" || cfg.CurrentCompanyID != "0" {
		t.Fatalf("unexpected default company IDs: %#v", cfg)
	}
	if cfg.Companies == nil {
		t.Fatal("companies map should be initialized")
	}
	if got := configPath(); got != filepath.Join(dir, appName, "config.json") {
		t.Fatalf("config path = %s", got)
	}
}

func TestSetAndCurrentCompany(t *testing.T) {
	withTempConfig(t)

	if err := setCurrentCompany("12345", "Test Company", "Role: admin"); err != nil {
		t.Fatal(err)
	}
	id, err := currentCompanyID()
	if err != nil {
		t.Fatal(err)
	}
	if id != "12345" {
		t.Fatalf("current company = %s", id)
	}
	cfg, err := loadFullConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Companies["12345"].Name != "Test Company" {
		t.Fatalf("company not persisted: %#v", cfg.Companies["12345"])
	}
}
