package main

import (
	"embed"
	"errors"
	"fmt"
	"io"
	"os"
)

//go:embed openapi/minimal/*.json openapi/*-api-schema.json
var embeddedFiles embed.FS

var version = "dev"

var readStdin = func() ([]byte, error) {
	return io.ReadAll(os.Stdin)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(argv []string) error {
	if contains(argv, "--version") {
		fmt.Println(version)
		return nil
	}
	if contains(argv, "--help") && len(argv) == 1 {
		printUsage()
		return nil
	}

	parsed := parseCommand(argv)
	switch parsed.Group {
	case "configure":
		return configureCLI(configureOptionsFromArgs(argv))
	case "auth":
		if _, err := loadConfig(); err != nil {
			return err
		}
		out, err := handleAuth(parsed.Command, parsed.Args)
		if out != "" {
			fmt.Println(out)
		}
		return err
	case "company":
		if _, err := loadConfig(); err != nil {
			return err
		}
		out, err := handleCompany(parsed.Command, parsed.Args)
		if out != "" {
			fmt.Println(out)
		}
		return err
	case "accounting", "hr", "invoice", "pm", "sm":
		if _, err := loadConfig(); err != nil {
			return err
		}
		service := apiType(parsed.Group)
		if parsed.Command == "ls" {
			fmt.Println(listEndpoints(service, firstArg(parsed.Args)))
			return nil
		}
		if parsed.Command == "api" {
			out, err := handleAPICommand(service, parsed.Method, parsed.Args)
			if out != "" {
				fmt.Println(out)
			}
			return err
		}
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", parsed.Command)
		printUsage()
		return errors.New("unknown command")
	case "help":
		printUsage()
		return nil
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", parsed.Group)
		printUsage()
		return errors.New("unknown command")
	}
}

func printUsage() {
	fmt.Printf(`freee CLI v%s

Usage: freee <command> [options]

Setup:
  freee configure           OAuth認証と事業所の設定を対話式で行います
  freee configure --force   保存済みのログイン情報をリセットして再設定
  freee configure --no-open ブラウザを開かず認証URLだけ表示
  freee configure --remote  リモート環境向けのPort Forwardingガイドを表示

Auth:
  freee auth login          freee にログイン
  freee auth login --no-open ブラウザを開かず認証URLだけ表示
  freee auth login --remote  リモート環境向けのPort Forwardingガイドを表示
  freee auth logout         ログアウト
  freee auth refresh        トークンのリフレッシュを試行
  freee auth status         認証状態を表示

Company:
  freee company ls          事業所一覧を表示
  freee company set <id>    操作対象の事業所を設定
  freee company current     現在の事業所を表示

API:
  freee <service> ls [filter]           エンドポイント一覧（filterで絞込可）
  freee <service> get <path>            GET リクエスト
  freee <service> post <path>           POST リクエスト
  freee <service> post receipts <file> ファイルアップロード
  freee <service> put <path>            PUT リクエスト
  freee <service> delete <path>         DELETE リクエスト
  freee <service> patch <path>          PATCH リクエスト

  service: accounting, hr, invoice, pm, sm
  path: deals, approval_requests, partners, etc. (/api/1/ は省略可)

  Docs:
    freee <service> <path> --help
    freee <service> get <path> --help
    freee <service> get <path> --help --response
    freee <service> get <path> --spec

  Input syntax:
    key==val    クエリパラメータ
    key=val     ボディパラメータ（文字列）
    key:=json   ボディパラメータ（JSON値）
    -d '{}'     JSON ボディを直接指定
    -d @file    JSON ボディをファイルから読み込み
    -d -        JSON ボディを標準入力から読み込み
    --json      レスポンスを生JSONで表示
    --max=N     表示件数（デフォルト: 10）
    --verbose   リクエスト先URLとボディを表示

Options:
  --version                 バージョンを表示
  --help                    ヘルプを表示
`, version)
}
