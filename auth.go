package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

func handleAuth(command string, args []string) (string, error) {
	switch command {
	case "login":
		if _, err := performOAuth(oauthOptionsFromArgs(args)); err != nil {
			return "Authentication failed: " + err.Error(), nil
		}
		return "Authentication successful.", nil
	case "status":
		tokens, err := loadTokens()
		if err != nil {
			return "", err
		}
		if tokens == nil {
			return "Not authenticated. Run `freee auth login` to authenticate.", nil
		}
		if tokenValid(tokens) {
			return fmt.Sprintf("Authenticated. Token expires at %s.", time.UnixMilli(tokens.ExpiresAt).UTC().Format(time.RFC3339)), nil
		}
		return "Token expired. Run `freee auth login` to re-authenticate.", nil
	case "refresh":
		tokens, err := loadTokens()
		if err != nil {
			return "", err
		}
		if tokens == nil {
			return "Not authenticated. Run `freee auth login` to authenticate.", nil
		}
		newTokens, err := refreshAccessToken(tokens.RefreshToken)
		if err != nil {
			return "Token refresh failed: " + err.Error(), nil
		}
		return fmt.Sprintf("Token refresh successful. Token expires at %s.", time.UnixMilli(newTokens.ExpiresAt).UTC().Format(time.RFC3339)), nil
	case "logout":
		if err := clearTokens(); err != nil {
			return "", err
		}
		return "Logged out. Tokens have been cleared.", nil
	default:
		return "Usage: freee auth [login|status|refresh|logout]", nil
	}
}

func performOAuth(options oauthOptions) (*tokenData, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	fmt.Print("ステップ 2/3: OAuth認証\n\n")
	if options.Remote {
		printRemoteOAuthGuide(os.Stdout, cfg.OAuth.CallbackPort)
	}
	if options.NoOpen || options.Remote {
		fmt.Println("ブラウザは自動起動しません。表示される認証URLを手元のブラウザで開いてください。")
	} else {
		fmt.Println("ブラウザで認証ページを開きます...")
	}
	codeVerifier := randomBase64URL(32)
	sum := sha256.Sum256([]byte(codeVerifier))
	codeChallenge := base64.RawURLEncoding.EncodeToString(sum[:])
	state := randomBase64URL(16)

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)
	server := &http.Server{Addr: fmt.Sprintf("127.0.0.1:%d", cfg.OAuth.CallbackPort)}
	mux := http.NewServeMux()
	server.Handler = mux
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/callback" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, "<h1>freee OAuth Server</h1><p>コールバックサーバーが稼働中です。</p>")
			return
		}
		if got := r.URL.Query().Get("state"); got != state {
			http.Error(w, "Invalid state", http.StatusBadRequest)
			errCh <- errors.New("invalid OAuth state")
			return
		}
		if e := r.URL.Query().Get("error"); e != "" {
			http.Error(w, e, http.StatusBadRequest)
			errCh <- errors.New(e)
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "Missing code", http.StatusBadRequest)
			errCh <- errors.New("missing authorization code")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<h1>認証が完了しました</h1><p>このウィンドウを閉じてCLIに戻ってください。</p>")
		codeCh <- code
	})
	ln, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return nil, fmt.Errorf("ポート %d は既に使用されています: %w", cfg.OAuth.CallbackPort, err)
	}
	go func() {
		if err := server.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	defer server.Shutdown(context.Background())

	authURL := buildAuthURL(codeChallenge, state, cfg.OAuth.RedirectURI, cfg)
	fmt.Printf("\n認証URL: %s\n\n", authURL)
	if !options.NoOpen && !options.Remote {
		if err := openBrowser(authURL); err != nil {
			fmt.Println("ブラウザを自動起動できませんでした。上記の認証URLを手元のブラウザで開いてください。")
		}
	}
	fmt.Println("ブラウザで認証を完了してください...")

	select {
	case code := <-codeCh:
		fmt.Println("認証コードを受け取りました。")
		return exchangeCodeForTokens(code, codeVerifier, cfg.OAuth.RedirectURI)
	case err := <-errCh:
		return nil, err
	case <-time.After(cfg.Auth.Timeout):
		return nil, errors.New("認証がタイムアウトしました（5分）")
	}
}

func printRemoteOAuthGuide(w io.Writer, port int) {
	fmt.Fprintln(w, "リモート環境で認証する場合:")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  1. 手元のPCから、このCLIが動いている環境へPort Forwardingしてください。")
	fmt.Fprintf(w, "     ssh -L %d:127.0.0.1:%d <user>@<remote-host>\n", port, port)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  2. freeeアプリのコールバックURLには次を登録してください。")
	fmt.Fprintf(w, "     http://127.0.0.1:%d/callback\n", port)
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  3. この後に表示される認証URLを手元のブラウザで開いてください。")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "VS Code Remote / Dev Container / Codespaces の場合は、同じポートをローカルへ転送してください。")
	fmt.Fprintln(w)
}

func buildAuthURL(codeChallenge, state, redirectURI string, cfg *config) string {
	params := url.Values{
		"response_type":         {"code"},
		"client_id":             {cfg.Freee.ClientID},
		"redirect_uri":          {redirectURI},
		"scope":                 {cfg.OAuth.Scope},
		"state":                 {state},
		"code_challenge":        {codeChallenge},
		"code_challenge_method": {"S256"},
	}
	return cfg.OAuth.AuthorizationEndpoint + "?" + params.Encode()
}

func exchangeCodeForTokens(code, codeVerifier, redirectURI string) (*tokenData, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {cfg.Freee.ClientID},
		"client_secret": {cfg.Freee.ClientSecret},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"code_verifier": {codeVerifier},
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
		return nil, fmt.Errorf("Token exchange failed: %d %s", resp.StatusCode, responseErrorInfo(resp))
	}
	var tr tokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return nil, err
	}
	tokens := createTokenData(tr, "", cfg.OAuth.Scope)
	return &tokens, saveTokens(tokens)
}

func oauthOptionsFromArgs(args []string) oauthOptions {
	return oauthOptions{
		NoOpen: contains(args, "--no-open"),
		Remote: contains(args, "--remote"),
	}
}
