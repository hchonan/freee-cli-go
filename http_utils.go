package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func responseErrorInfo(resp *http.Response) string {
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if len(data) == 0 {
		return resp.Status
	}
	return string(data)
}

func apiErrorMessage(resp *http.Response) string {
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if len(data) == 0 {
		return fmt.Sprintf("API request failed: %d %s", resp.StatusCode, resp.Status)
	}
	return fmt.Sprintf("API request failed: %d %s", resp.StatusCode, string(data))
}

func userAgent() string {
	return fmt.Sprintf("%s/%s (CLI; +https://github.com/hchonan/freee-cli-go)", userAgentName, version)
}

func httpClient() *http.Client {
	return &http.Client{Timeout: 60 * time.Second}
}

func openBrowser(target string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", target)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	return cmd.Start()
}

func randomBase64URL(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return base64.RawURLEncoding.EncodeToString(buf)
}

func isBinaryContentType(contentType string) bool {
	for _, t := range []string{"application/pdf", "application/octet-stream", "image/", "text/csv"} {
		if strings.Contains(contentType, t) {
			return true
		}
	}
	return false
}

func extensionFromContentType(contentType string) string {
	mapping := map[string]string{"application/pdf": ".pdf", "image/png": ".png", "image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp", "text/csv": ".csv"}
	for k, v := range mapping {
		if strings.Contains(contentType, k) {
			return v
		}
	}
	return ".bin"
}
