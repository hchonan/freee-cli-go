package main

import "time"

type config struct {
	Freee struct {
		ClientID     string
		ClientSecret string
		CompanyID    string
		APIURL       string
	}
	OAuth struct {
		CallbackPort          int
		RedirectURI           string
		AuthorizationEndpoint string
		TokenEndpoint         string
		Scope                 string
	}
	Auth struct {
		Timeout time.Duration
	}
}

type companyConfig struct {
	ID          string `json:"id"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	AddedAt     int64  `json:"addedAt"`
	LastUsed    int64  `json:"lastUsed,omitempty"`
}

type fullConfig struct {
	ClientID         string                   `json:"clientId,omitempty"`
	ClientSecret     string                   `json:"clientSecret,omitempty"`
	CallbackPort     int                      `json:"callbackPort,omitempty"`
	DefaultCompanyID string                   `json:"defaultCompanyId"`
	CurrentCompanyID string                   `json:"currentCompanyId"`
	Companies        map[string]companyConfig `json:"companies"`
	DownloadDir      string                   `json:"downloadDir,omitempty"`
}
