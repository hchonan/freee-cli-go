package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

var cachedConfig *config

func configDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, appName)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", appName)
	}
	return filepath.Join(home, ".config", appName)
}

func configPath() string { return filepath.Join(configDir(), "config.json") }

func tokenPath() string { return filepath.Join(configDir(), "tokens.json") }

func loadFullConfig() (fullConfig, error) {
	var cfg fullConfig
	data, err := os.ReadFile(configPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			cfg = fullConfig{DefaultCompanyID: "0", CurrentCompanyID: "0", Companies: map[string]companyConfig{}}
			return cfg, saveFullConfig(cfg)
		}
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	if cfg.DefaultCompanyID == "" {
		cfg.DefaultCompanyID = "0"
	}
	if cfg.CurrentCompanyID == "" {
		cfg.CurrentCompanyID = "0"
	}
	if cfg.Companies == nil {
		cfg.Companies = map[string]companyConfig{}
	}
	return cfg, nil
}

func saveFullConfig(cfg fullConfig) error {
	if err := os.MkdirAll(configDir(), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath(), data, 0o600)
}

func loadConfig() (*config, error) {
	if cachedConfig != nil {
		return cachedConfig, nil
	}
	full, err := loadFullConfig()
	if err != nil {
		return nil, err
	}
	clientID, clientSecret := os.Getenv("FREEE_CLIENT_ID"), os.Getenv("FREEE_CLIENT_SECRET")
	port := parsePort(os.Getenv("FREEE_CALLBACK_PORT"), defaultCallbackPort)
	if clientID == "" && clientSecret == "" {
		clientID, clientSecret = full.ClientID, full.ClientSecret
		if full.CallbackPort != 0 {
			port = full.CallbackPort
		}
	} else if clientID == "" || clientSecret == "" {
		return nil, errors.New("FREEE_CLIENT_ID と FREEE_CLIENT_SECRET は両方設定してください")
	} else {
		fmt.Fprintln(os.Stderr, "Warning: 環境変数での認証情報設定は非推奨です。")
	}
	if clientID == "" || clientSecret == "" {
		return nil, errors.New("認証情報が設定されていません。`freee configure` を実行してセットアップしてください。")
	}
	cfg := &config{}
	cfg.Freee.ClientID = clientID
	cfg.Freee.ClientSecret = clientSecret
	cfg.Freee.CompanyID = "0"
	cfg.Freee.APIURL = freeeAPIURL
	cfg.OAuth.CallbackPort = port
	cfg.OAuth.RedirectURI = fmt.Sprintf("http://127.0.0.1:%d/callback", port)
	cfg.OAuth.AuthorizationEndpoint = "https://accounts.secure.freee.co.jp/public_api/authorize"
	cfg.OAuth.TokenEndpoint = "https://accounts.secure.freee.co.jp/public_api/token"
	cfg.OAuth.Scope = "read write"
	cfg.Auth.Timeout = authTimeout
	cachedConfig = cfg
	return cfg, nil
}

func parsePort(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return fallback
	}
	return port
}

func currentCompanyID() (string, error) {
	cfg, err := loadFullConfig()
	if err != nil {
		return "", err
	}
	return cfg.CurrentCompanyID, nil
}

func setCurrentCompany(companyID, name, description string) error {
	cfg, err := loadFullConfig()
	if err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	existing := cfg.Companies[companyID]
	if existing.ID == "" {
		existing = companyConfig{ID: companyID, Name: "Company " + companyID, AddedAt: now}
	}
	if name != "" {
		existing.Name = name
	}
	if description != "" {
		existing.Description = description
	}
	existing.LastUsed = now
	cfg.Companies[companyID] = existing
	cfg.CurrentCompanyID = companyID
	return saveFullConfig(cfg)
}

func downloadDir() (string, error) {
	cfg, err := loadFullConfig()
	if err != nil {
		return "", err
	}
	if cfg.DownloadDir != "" {
		return cfg.DownloadDir, nil
	}
	return os.TempDir(), nil
}
