package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

func loadTokens() (*tokenData, error) {
	data, err := os.ReadFile(tokenPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var tokens tokenData
	if err := json.Unmarshal(data, &tokens); err != nil {
		return nil, err
	}
	if tokens.AccessToken == "" || tokens.RefreshToken == "" || tokens.ExpiresAt == 0 {
		return nil, errors.New("invalid token file")
	}
	return &tokens, nil
}

func saveTokens(tokens tokenData) error {
	if err := os.MkdirAll(configDir(), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(tokens, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(tokenPath(), data, 0o600)
}

func clearTokens() error {
	err := os.Remove(tokenPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func tokenValid(tokens *tokenData) bool {
	return tokens != nil && time.Now().UnixMilli() < tokens.ExpiresAt
}

func getValidAccessToken() (string, error) {
	tokens, err := loadTokens()
	if err != nil || tokens == nil {
		return "", err
	}
	if tokenValid(tokens) {
		return tokens.AccessToken, nil
	}
	newTokens, err := refreshAccessToken(tokens.RefreshToken)
	if err != nil {
		return "", err
	}
	return newTokens.AccessToken, nil
}

func refreshAccessToken(refreshToken string) (*tokenData, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	form := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {cfg.Freee.ClientID},
		"client_secret": {cfg.Freee.ClientSecret},
	}
	req, err := http.NewRequest(http.MethodPost, cfg.OAuth.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", userAgent())
	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Token refresh failed: %d %s", resp.StatusCode, responseErrorInfo(resp))
	}
	var tr tokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return nil, err
	}
	tokens := createTokenData(tr, refreshToken, cfg.OAuth.Scope)
	return &tokens, saveTokens(tokens)
}

func createTokenData(tr tokenResponse, fallbackRefresh, fallbackScope string) tokenData {
	refresh := tr.RefreshToken
	if refresh == "" {
		refresh = fallbackRefresh
	}
	tokenType := tr.TokenType
	if tokenType == "" {
		tokenType = "Bearer"
	}
	scope := tr.Scope
	if scope == "" {
		scope = fallbackScope
	}
	return tokenData{AccessToken: tr.AccessToken, RefreshToken: refresh, ExpiresAt: time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second).UnixMilli(), TokenType: tokenType, Scope: scope}
}
