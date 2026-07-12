package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type configureOptions struct {
	Force bool
	OAuth oauthOptions
}

func configureOptionsFromArgs(args []string) configureOptions {
	oauth := oauthOptionsFromArgs(args)
	return configureOptions{
		Force: contains(args, "--force"),
		OAuth: oauth,
	}
}

func configureCLI(options configureOptions) error {
	fmt.Print("\n=== freee Configuration Setup ===\n\n")
	if options.Force {
		fmt.Println("保存済みのログイン情報をリセットしています...")
		_ = clearTokens()
		_ = os.Remove(configPath())
		cachedConfig = nil
		fmt.Print("リセットが完了しました。\n\n")
	}
	fmt.Println("このウィザードでは、freee CLIの設定と認証を対話式で行います。")
	fmt.Print("freee OAuth認証情報が必要です。\n\n")
	full, err := loadFullConfig()
	if err != nil {
		return err
	}
	reader := bufio.NewReader(os.Stdin)
	defaultPort := full.CallbackPort
	if defaultPort == 0 {
		defaultPort = defaultCallbackPort
	}
	fmt.Print("ステップ 1/3: OAuth認証情報の入力\n\n")
	fmt.Printf("freee アプリのコールバックURLには http://127.0.0.1:%d/callback を設定してください。\n\n", defaultPort)
	clientID := prompt(reader, "FREEE_CLIENT_ID", full.ClientID, false)
	clientSecret := prompt(reader, "FREEE_CLIENT_SECRET", full.ClientSecret, true)
	portText := prompt(reader, "コールバックポート", strconv.Itoa(defaultPort), false)
	port := parsePort(portText, defaultPort)
	if clientID == "" || clientSecret == "" {
		return errors.New("CLIENT_ID と CLIENT_SECRET は必須です")
	}
	full.ClientID, full.ClientSecret, full.CallbackPort = clientID, clientSecret, port
	if err := saveFullConfig(full); err != nil {
		return err
	}
	cachedConfig = nil
	if _, err := loadConfig(); err != nil {
		return err
	}
	tokens, err := performOAuth(options.OAuth)
	if err != nil {
		return err
	}
	companies, err := fetchCompanies(tokens.AccessToken)
	if err != nil {
		return err
	}
	if len(companies) == 0 {
		return errors.New("利用可能な事業所がありません")
	}
	fmt.Print("ステップ 3/3: 操作対象の事業所の選択\n\n")
	for i, c := range companies {
		name := c.DisplayName
		if name == "" {
			name = c.Name
		}
		fmt.Printf("  %d) %s (ID: %d) - %s\n", i+1, name, c.ID, c.Role)
	}
	choiceText := prompt(reader, "番号を選択", "1", false)
	choice, _ := strconv.Atoi(choiceText)
	if choice < 1 || choice > len(companies) {
		choice = 1
	}
	selected := companies[choice-1]
	now := time.Now().UnixMilli()
	newCfg := fullConfig{
		ClientID:         clientID,
		ClientSecret:     clientSecret,
		CallbackPort:     port,
		DefaultCompanyID: strconv.Itoa(selected.ID),
		CurrentCompanyID: strconv.Itoa(selected.ID),
		Companies:        map[string]companyConfig{},
	}
	for _, c := range companies {
		id := strconv.Itoa(c.ID)
		name := c.DisplayName
		if name == "" {
			name = c.Name
		}
		entry := companyConfig{ID: id, Name: name, Description: "Role: " + c.Role, AddedAt: now}
		if c.ID == selected.ID {
			entry.LastUsed = now
		}
		newCfg.Companies[id] = entry
	}
	if err := saveFullConfig(newCfg); err != nil {
		return err
	}
	fmt.Println("\nセットアップ完了!")
	fmt.Println("freee CLI を使って API を操作できます:")
	fmt.Println("  freee auth status")
	fmt.Println("  freee accounting ls")
	return nil
}

func prompt(reader *bufio.Reader, label, initial string, secret bool) string {
	if initial != "" {
		if secret {
			fmt.Printf("%s (変更しない場合は空欄): ", label)
		} else {
			fmt.Printf("%s [%s]: ", label, initial)
		}
	} else {
		fmt.Printf("%s: ", label)
	}
	text, _ := reader.ReadString('\n')
	text = strings.TrimSpace(text)
	if text == "" {
		return initial
	}
	return text
}
