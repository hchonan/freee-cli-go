package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func handleCompany(command string, args []string) (string, error) {
	switch command {
	case "current":
		id, err := currentCompanyID()
		if err != nil {
			return "", err
		}
		if id == "" || id == "0" {
			return "No company set", nil
		}
		cfg, err := loadFullConfig()
		if err != nil {
			return "", err
		}
		if info := cfg.Companies[id]; info.Name != "" {
			return fmt.Sprintf("Current company: %s (ID: %s)", info.Name, id), nil
		}
		return "Current company: ID: " + id, nil
	case "set":
		if len(args) == 0 {
			return "Usage: freee company set <company_id>", nil
		}
		return "Company set to: " + args[0], setCurrentCompany(args[0], "", "")
	case "ls":
		token, err := getValidAccessToken()
		if err != nil {
			return "", err
		}
		if token == "" {
			return "Not authenticated. Run \"freee auth login\" first.", nil
		}
		result, err := makeAPIRequest("GET", "/api/1/companies", map[string]string{}, nil, freeeAPIURL)
		if err != nil {
			return "", err
		}
		obj, _ := result.(map[string]any)
		items, _ := obj["companies"].([]any)
		if len(items) == 0 {
			return "No companies found.", nil
		}
		lines := []string{"ID\tName\tRole"}
		for _, item := range items {
			c, _ := item.(map[string]any)
			lines = append(lines, fmt.Sprintf("%v\t%v\t%v", c["id"], c["name"], c["role"]))
		}
		return strings.Join(lines, "\n"), nil
	default:
		return "Usage: freee company <command>\n\nCommands:\n  current    Show current company\n  set <id>   Set current company\n  ls         List available companies", nil
	}
}

func fetchCompanies(accessToken string) ([]company, error) {
	if companies, err := fetchAccountingCompanies(accessToken); err == nil && len(companies) > 0 {
		return companies, nil
	}
	return fetchHRCompanies(accessToken)
}

func fetchAccountingCompanies(accessToken string) ([]company, error) {
	req, _ := http.NewRequest(http.MethodGet, freeeAPIURL+"/api/1/companies", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("User-Agent", userAgent())
	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("事業所一覧の取得に失敗しました: %d %s", resp.StatusCode, responseErrorInfo(resp))
	}
	var parsed struct {
		Companies []company `json:"companies"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	return parsed.Companies, nil
}

func fetchHRCompanies(accessToken string) ([]company, error) {
	req, _ := http.NewRequest(http.MethodGet, freeeAPIURL+"/hr/api/v1/users/me", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("User-Agent", userAgent())
	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("事業所一覧の取得に失敗しました（HR API）: %d %s", resp.StatusCode, responseErrorInfo(resp))
	}
	var parsed struct {
		Companies []company `json:"companies"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	for i := range parsed.Companies {
		if parsed.Companies[i].DisplayName == "" {
			parsed.Companies[i].DisplayName = parsed.Companies[i].Name
		}
	}
	return parsed.Companies, nil
}
