package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func executeAPIRequest(service apiType, input apiInput) (string, error) {
	token, err := getValidAccessToken()
	if err != nil {
		return "", err
	}
	if token == "" {
		return "Not authenticated. Run: freee auth login", nil
	}
	method := input.Method
	if method == "" {
		if input.Body != nil {
			method = "POST"
		} else {
			method = "GET"
		}
	}
	apiPath := expandPath(service, input.Path)
	validation := validatePath(service, method, apiPath)
	if !validation.Valid {
		return validation.Message, nil
	}
	companyID, err := currentCompanyID()
	if err != nil {
		return "", err
	}
	query := map[string]string{}
	for k, v := range input.Query {
		query[k] = v
	}
	if companyID != "" {
		if _, ok := query["company_id"]; !ok {
			query["company_id"] = companyID
		}
	}
	body := input.Body
	if body != nil && companyID != "" {
		if _, ok := body["company_id"]; !ok {
			if n, err := strconv.Atoi(companyID); err == nil {
				body["company_id"] = n
			} else {
				body["company_id"] = companyID
			}
		}
	}
	if len(input.FilePaths) > 0 && strings.HasSuffix(apiPath, "/receipts") && strings.EqualFold(method, "POST") {
		result, err := uploadReceipt(input.FilePaths[0], body)
		if err != nil {
			return "", err
		}
		if hasFlag(input.Flags, "--json") {
			return marshalIndent(result), nil
		}
		if obj, ok := result.(map[string]any); ok {
			if key, value := findSingleResource(obj); key != "" {
				return formatSingleResource(key, value), nil
			}
		}
		return marshalIndent(result), nil
	}
	if hasFlag(input.Flags, "--verbose") {
		u := validation.BaseURL + apiPath
		if len(query) > 0 {
			q := url.Values{}
			for k, v := range query {
				q.Set(k, v)
			}
			u += "?" + q.Encode()
		}
		fmt.Fprintln(os.Stderr, method, u)
		if body != nil {
			fmt.Fprintln(os.Stderr, "Body:", marshalCompact(body))
		}
	}
	result, err := makeAPIRequest(method, apiPath, query, body, validation.BaseURL)
	if err != nil {
		return "", err
	}
	if result == nil {
		return "(no content)", nil
	}
	if bin, ok := result.(binaryFileResponse); ok {
		return "File saved: " + bin.FilePath, nil
	}
	if hasFlag(input.Flags, "--json") {
		return marshalIndent(result), nil
	}
	return formatCompact(result, maxItems(input.Flags)), nil
}

func makeAPIRequest(method, apiPath string, params map[string]string, body map[string]any, base string) (any, error) {
	companyID, _ := currentCompanyID()
	accessToken, err := getValidAccessToken()
	if err != nil {
		return nil, err
	}
	if accessToken == "" {
		return nil, fmt.Errorf("認証が必要です。freee auth login で認証を行ってください。\n現在の事業所ID: %s", companyID)
	}
	if base == "" {
		base = freeeAPIURL
	}
	u, err := url.Parse(strings.TrimRight(base, "/") + "/" + strings.TrimLeft(apiPath, "/"))
	if err != nil {
		return nil, err
	}
	q := u.Query()
	for k, v := range params {
		q.Add(k, v)
	}
	u.RawQuery = q.Encode()
	var reader io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, u.String(), reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent())
	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("認証エラーが発生しました。freee auth login で再認証を行ってください。\n現在の事業所ID: %s\nエラー詳細: %d %s", companyID, resp.StatusCode, responseErrorInfo(resp))
	}
	if resp.StatusCode == http.StatusForbidden {
		return nil, fmt.Errorf("アクセス拒否 (403): %s\n事業所ID: %s", responseErrorInfo(resp), companyID)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%s", apiErrorMessage(resp))
	}
	contentType := resp.Header.Get("Content-Type")
	if isBinaryContentType(contentType) {
		dir, _ := downloadDir()
		name := fmt.Sprintf("freee_download_%d%s", time.Now().UnixMilli(), extensionFromContentType(contentType))
		filePath := filepath.Join(dir, name)
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(filePath, data, 0o600); err != nil {
			return nil, err
		}
		return binaryFileResponse{FilePath: filePath, MimeType: contentType, Size: int64(len(data))}, nil
	}
	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil || len(data) == 0 {
		return nil, err
	}
	parsed, err := decodeJSONUseNumber(data)
	if err != nil {
		return nil, fmt.Errorf("Failed to parse API response as JSON. Status: %d, Content-Type: %s, Body preview: %s", resp.StatusCode, contentType, preview(data, 200))
	}
	return parsed, nil
}

func uploadReceipt(filePath string, options map[string]any) (any, error) {
	resolved, err := filepath.Abs(filePath)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(resolved)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("ファイルが見つかりません: %s", resolved)
		}
		if errors.Is(err, os.ErrPermission) {
			return nil, fmt.Errorf("ファイルの読み取り権限がありません: %s", resolved)
		}
		return nil, err
	}
	if len(data) > 64*1024*1024 {
		return nil, fmt.Errorf("ファイルサイズが上限(64MB)を超えています: %.1fMB", float64(len(data))/(1024*1024))
	}
	companyID, _ := currentCompanyID()
	accessToken, err := getValidAccessToken()
	if err != nil {
		return nil, err
	}
	if accessToken == "" {
		return nil, errors.New("認証が必要です。freee auth login で認証を行ってください")
	}
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("receipt", filepath.Base(resolved))
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(data); err != nil {
		return nil, err
	}
	_ = writer.WriteField("company_id", companyID)
	for k, v := range options {
		if k != "company_id" {
			_ = writer.WriteField(k, fmt.Sprint(v))
		}
	}
	writer.Close()
	req, err := http.NewRequest(http.MethodPost, freeeAPIURL+"/api/1/receipts", &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("User-Agent", userAgent())
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%s", apiErrorMessage(resp))
	}
	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	parsed, err := decodeJSONUseNumber(respData)
	if err != nil {
		return nil, err
	}
	return parsed, nil
}
