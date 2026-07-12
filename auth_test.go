package main

import (
	"strings"
	"testing"
	"time"
)

func TestHandleAuthStatus(t *testing.T) {
	withTempConfig(t)

	out, err := handleAuth("status", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Not authenticated") {
		t.Fatalf("unexpected unauthenticated status: %s", out)
	}

	if err := saveTokens(tokenData{
		AccessToken:  "access",
		RefreshToken: "refresh",
		ExpiresAt:    time.Now().Add(time.Hour).UnixMilli(),
		TokenType:    "Bearer",
		Scope:        "read write",
	}); err != nil {
		t.Fatal(err)
	}
	out, err = handleAuth("status", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Authenticated.") {
		t.Fatalf("unexpected authenticated status: %s", out)
	}
}

func TestHandleAuthLogout(t *testing.T) {
	withTempConfig(t)
	if err := saveTokens(tokenData{
		AccessToken:  "access",
		RefreshToken: "refresh",
		ExpiresAt:    time.Now().Add(time.Hour).UnixMilli(),
		TokenType:    "Bearer",
		Scope:        "read write",
	}); err != nil {
		t.Fatal(err)
	}

	out, err := handleAuth("logout", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Logged out") {
		t.Fatalf("unexpected logout output: %s", out)
	}
	if tokens, err := loadTokens(); err != nil || tokens != nil {
		t.Fatalf("tokens after logout = %#v, %v", tokens, err)
	}
}
