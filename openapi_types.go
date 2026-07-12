package main

type minimalSchema struct {
	Paths map[string]minimalPathItem `json:"paths"`
}

type minimalPathItem struct {
	Get    *minimalOperation `json:"get,omitempty"`
	Post   *minimalOperation `json:"post,omitempty"`
	Put    *minimalOperation `json:"put,omitempty"`
	Delete *minimalOperation `json:"delete,omitempty"`
	Patch  *minimalOperation `json:"patch,omitempty"`
}

type minimalOperation struct {
	Summary     string             `json:"summary,omitempty"`
	Description string             `json:"description,omitempty"`
	Parameters  []minimalParameter `json:"parameters,omitempty"`
	HasJSONBody bool               `json:"hasJsonBody,omitempty"`
}

type minimalParameter struct {
	Name        string `json:"name"`
	In          string `json:"in"`
	Required    bool   `json:"required,omitempty"`
	Description string `json:"description,omitempty"`
	Type        string `json:"type"`
}

type validationResult struct {
	Valid      bool
	Message    string
	Operation  *minimalOperation
	ActualPath string
	Service    apiType
	BaseURL    string
}
