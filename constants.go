package main

import "time"

const (
	appName             = "freee-mcp"
	defaultCallbackPort = 54321
	authTimeout         = 5 * time.Minute
	freeeAPIURL         = "https://api.freee.co.jp"
	userAgentName       = "freee-cli"
)

type apiType string

const (
	accounting apiType = "accounting"
	hr         apiType = "hr"
	invoice    apiType = "invoice"
	pm         apiType = "pm"
	sm         apiType = "sm"
)

var apiOrder = []apiType{accounting, hr, invoice, pm, sm}

type apiMetadata struct {
	SchemaFile string
	FullFile   string
	BaseURL    string
	Name       string
	Prefix     string
}

var apiMeta = map[apiType]apiMetadata{
	accounting: {SchemaFile: "accounting.json", FullFile: "accounting-api-schema.json", BaseURL: "https://api.freee.co.jp", Name: "freee会計 API", Prefix: "/api/1/"},
	hr:         {SchemaFile: "hr.json", FullFile: "hr-api-schema.json", BaseURL: "https://api.freee.co.jp/hr", Name: "freee人事労務 API", Prefix: "/api/v1/"},
	invoice:    {SchemaFile: "invoice.json", FullFile: "invoice-api-schema.json", BaseURL: "https://api.freee.co.jp/iv", Name: "freee請求書 API", Prefix: "/"},
	pm:         {SchemaFile: "pm.json", FullFile: "pm-api-schema.json", BaseURL: "https://api.freee.co.jp/pm", Name: "freee工数管理 API", Prefix: "/"},
	sm:         {SchemaFile: "sm.json", FullFile: "sm-api-schema.json", BaseURL: "https://api.freee.co.jp/sm", Name: "freee販売 API", Prefix: "/"},
}
