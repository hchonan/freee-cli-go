# freee CLI

## 0.3.1

### Patch Changes

- `freee auth refresh` を追加し、保存済みの refresh token を使って明示的にトークン更新を試行可能に変更

## 0.3.0

### Minor Changes

- Codex に依頼して TypeScript 実装から Go 単一バイナリの CLI へ移植
- OpenAPI スキーマを `go:embed` でバイナリに埋め込み、`ls`、`--help`、`--spec` をランタイムファイル依存なしで実行可能に変更
- GitHub Actions を Go のテスト・ビルド・GitHub Release 配布へ更新
- npm/Bun/Changesets/Vitest/Biome など Node 系ツールチェーンを削除
- このリリースから `yamitzky/freee-cli` をフォークし、本リポジトリでのバージョン管理を開始
