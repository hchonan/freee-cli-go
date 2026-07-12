package main

import (
	"testing"
	"time"
)

func TestCreateTokenData(t *testing.T) {
	before := time.Now().Add(time.Hour).UnixMilli()
	got := createTokenData(tokenResponse{
		AccessToken:  "access",
		RefreshToken: "refresh",
		ExpiresIn:    3600,
		TokenType:    "Custom",
		Scope:        "read",
	}, "fallback-refresh", "fallback-scope")
	after := time.Now().Add(time.Hour).UnixMilli()

	if got.AccessToken != "access" || got.RefreshToken != "refresh" || got.TokenType != "Custom" || got.Scope != "read" {
		t.Fatalf("unexpected token data: %#v", got)
	}
	if got.ExpiresAt < before || got.ExpiresAt > after {
		t.Fatalf("expires_at = %d, want between %d and %d", got.ExpiresAt, before, after)
	}
}

func TestCreateTokenDataUsesFallbacks(t *testing.T) {
	got := createTokenData(tokenResponse{
		AccessToken: "access",
		ExpiresIn:   3600,
	}, "fallback-refresh", "fallback-scope")

	if got.RefreshToken != "fallback-refresh" {
		t.Fatalf("refresh token = %q", got.RefreshToken)
	}
	if got.TokenType != "Bearer" {
		t.Fatalf("token type = %q", got.TokenType)
	}
	if got.Scope != "fallback-scope" {
		t.Fatalf("scope = %q", got.Scope)
	}
}

func TestTokenStore(t *testing.T) {
	withTempConfig(t)

	if tokens, err := loadTokens(); err != nil || tokens != nil {
		t.Fatalf("new token store = %#v, %v", tokens, err)
	}

	want := tokenData{
		AccessToken:  "access",
		RefreshToken: "refresh",
		ExpiresAt:    time.Now().Add(time.Hour).UnixMilli(),
		TokenType:    "Bearer",
		Scope:        "read write",
	}
	if err := saveTokens(want); err != nil {
		t.Fatal(err)
	}
	got, err := loadTokens()
	if err != nil {
		t.Fatal(err)
	}
	if got.AccessToken != want.AccessToken || got.RefreshToken != want.RefreshToken {
		t.Fatalf("loaded tokens = %#v, want %#v", got, want)
	}
	if !tokenValid(got) {
		t.Fatal("saved token should be valid")
	}
	if err := clearTokens(); err != nil {
		t.Fatal(err)
	}
	if tokens, err := loadTokens(); err != nil || tokens != nil {
		t.Fatalf("cleared token store = %#v, %v", tokens, err)
	}
}

func TestTokenValid(t *testing.T) {
	if tokenValid(nil) {
		t.Fatal("nil token should be invalid")
	}
	if tokenValid(&tokenData{ExpiresAt: time.Now().Add(-time.Minute).UnixMilli()}) {
		t.Fatal("expired token should be invalid")
	}
	if !tokenValid(&tokenData{ExpiresAt: time.Now().Add(time.Minute).UnixMilli()}) {
		t.Fatal("future token should be valid")
	}
}
