package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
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

func TestHandleAuthRefresh(t *testing.T) {
	withTempConfig(t)

	var gotRefreshToken string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		gotRefreshToken = r.Form.Get("refresh_token")
		if r.Form.Get("grant_type") != "refresh_token" {
			t.Fatalf("grant_type = %q", r.Form.Get("grant_type"))
		}
		if r.Form.Get("client_id") != "client-id" || r.Form.Get("client_secret") != "client-secret" {
			t.Fatalf("unexpected client credentials: %s/%s", r.Form.Get("client_id"), r.Form.Get("client_secret"))
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"access_token":"new-access","refresh_token":"new-refresh","expires_in":3600,"token_type":"Bearer","scope":"read write"}`)
	}))
	defer server.Close()

	cachedConfig = &config{}
	cachedConfig.Freee.ClientID = "client-id"
	cachedConfig.Freee.ClientSecret = "client-secret"
	cachedConfig.OAuth.TokenEndpoint = server.URL
	cachedConfig.OAuth.Scope = "read write"

	if err := saveTokens(tokenData{
		AccessToken:  "old-access",
		RefreshToken: "old-refresh",
		ExpiresAt:    time.Now().Add(-time.Hour).UnixMilli(),
		TokenType:    "Bearer",
		Scope:        "read write",
	}); err != nil {
		t.Fatal(err)
	}

	out, err := handleAuth("refresh", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Token refresh successful.") {
		t.Fatalf("unexpected refresh output: %s", out)
	}
	if gotRefreshToken != "old-refresh" {
		t.Fatalf("refresh token sent = %q", gotRefreshToken)
	}
	tokens, err := loadTokens()
	if err != nil {
		t.Fatal(err)
	}
	if tokens.AccessToken != "new-access" || tokens.RefreshToken != "new-refresh" {
		t.Fatalf("tokens after refresh = %#v", tokens)
	}
}

func TestHandleAuthRefreshUnauthenticated(t *testing.T) {
	withTempConfig(t)

	out, err := handleAuth("refresh", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Not authenticated") {
		t.Fatalf("unexpected refresh output: %s", out)
	}
}
