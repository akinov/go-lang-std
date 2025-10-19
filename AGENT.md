# AGENT.md - 開発者向けドキュメント

このドキュメントは、Go TODO APIサーバープロジェクトの開発者向けガイドです。

## プロジェクト概要

### 目的

Go言語の学習を目的とした、実践的なTODO管理APIサーバーの実装プロジェクトです。
現代的なWebアプリケーション開発のベストプラクティスを学べる構成になっています。

### 技術的特徴

- **言語**: Go 1.25.3 (1.23以降推奨)
- **アーキテクチャ**: レイヤーアーキテクチャ (Repository/Service/Handler)
- **データベース**: SQLite
- **HTTPルーター**: Chi
- **ログ**: 構造化ログ (log/slog)
- **テスト**: 各層のユニットテスト完備

## アーキテクチャ

### レイヤー構成

```
HTTP Request
    ↓
┌─────────────────────────────┐
│ Handler層                    │  HTTPリクエスト/レスポンス処理
│ internal/handler/           │  - JSONエンコード/デコード
│                             │  - HTTPステータスコード
└─────────────────────────────┘
    ↓
┌─────────────────────────────┐
│ Service層                    │  ビジネスロジック
│ internal/service/           │  - バリデーション
│                             │  - ビジネスルール適用
└─────────────────────────────┘
    ↓
┌─────────────────────────────┐
│ Repository層                 │  データベース操作
│ internal/repository/        │  - CRUD操作
│                             │  - SQLクエリ実行
└─────────────────────────────┘
    ↓
┌─────────────────────────────┐
│ Model層                      │  データ構造定義
│ internal/model/             │  - 構造体定義
│                             │  - JSONタグ
└─────────────────────────────┘
```

### 依存関係の方向

各層は上位層が下位層に依存し、インターフェースを通じて疎結合を実現：

```
main.go
  ↓ (依存)
Handler (interface: Service)
  ↓ (依存)
Service (interface: Repository)
  ↓ (依存)
Repository (concrete: SQLite)
  ↓ (依存)
Model (structs)
```

### ディレクトリ構造

```
go-lang-std/
├── cmd/                      # アプリケーションエントリーポイント
│   └── api/
│       └── main.go          # メインサーバー、依存性注入、ルーティング
├── internal/                 # 非公開パッケージ（外部からインポート不可）
│   ├── model/               # データモデル
│   │   └── todo.go
│   ├── repository/          # データベース層
│   │   ├── todo.go
│   │   └── todo_test.go
│   ├── service/             # ビジネスロジック層
│   │   ├── todo.go
│   │   └── todo_test.go
│   └── handler/             # HTTPハンドラー層
│       ├── todo.go
│       ├── todo_test.go
│       └── error.go
├── .gitignore
├── go.mod
├── go.sum
├── README.md                # ユーザー向けドキュメント
└── AGENT.md                 # このファイル（開発者向け）
```

## コミット規約

このプロジェクトでは **Conventional Commits** 形式を採用しています。

### 基本フォーマット

```
<type>(<scope>): <subject>

<body>
```

### Type（必須）

| Type | 説明 | 使用例 |
|------|------|--------|
| `feat` | 新機能の追加 | `feat(handler): add RESTful API endpoints` |
| `fix` | バグ修正 | `fix(service): correct validation logic` |
| `docs` | ドキュメントのみの変更 | `docs: update API documentation` |
| `style` | コードの動作に影響しない変更（フォーマット等） | `style: format code with gofmt` |
| `refactor` | リファクタリング | `refactor(repository): simplify query logic` |
| `test` | テストの追加・修正 | `test(service): add validation test cases` |
| `chore` | ビルドプロセスやツールの変更 | `chore: update dependencies` |
| `perf` | パフォーマンス改善 | `perf(repository): add database index` |

### Scope（任意）

変更の影響範囲を示します：

- `model` - データモデル層
- `repository` - リポジトリ層
- `service` - サービス層
- `handler` - ハンドラー層
- `api` - メインサーバー
- `deps` - 依存関係

### このプロジェクトのコミット例

実際のコミット履歴：

```bash
# プロジェクト初期化
git log --oneline
b412f6d docs: add comprehensive README with API documentation
4fe1c77 feat(api): add main server with routing and middleware
c0b1025 feat(handler): implement RESTful API handlers
65fa8fa feat(service): implement Todo service layer
7fda842 feat(repository): implement Todo repository layer
1ae39c2 feat(model): add Todo data model
43a24ca chore: initialize Go project with dependencies
```

### 良いコミットメッセージの例

```
feat(handler): implement RESTful API handlers

- Implement 5 RESTful endpoints (GET, POST, PUT, DELETE)
- Add unified error response handling
- Return appropriate HTTP status codes
- Use structured logging (log/slog)
- Include comprehensive unit tests for all endpoints
```

```
fix(service): correct title validation logic

Fixes an issue where titles with only whitespace were accepted.
Now properly trims whitespace before validation.

Closes #123
```

### コミット時のチェックリスト

- [ ] 型（type）が適切か
- [ ] スコープが明確か（該当する場合）
- [ ] 主題が現在形の動詞で始まっているか
- [ ] 主題が50文字以内か
- [ ] 本文で「何を」「なぜ」変更したかを説明しているか
- [ ] 関連するIssueがある場合、参照しているか

## 開発ワークフロー

### 1. 機能開発の流れ

```bash
# 1. ブランチを切る（任意、このプロジェクトでは直接mainに）
git checkout -b feat/new-feature

# 2. 実装とテスト
go test ./...

# 3. コミット（適切な粒度で）
git add <files>
git commit -m "feat(scope): description"

# 4. プッシュ
git push origin feat/new-feature
```

### 2. テスト実行

```bash
# 全テスト実行
go test ./...

# 詳細出力
go test -v ./...

# カバレッジ確認
go test -cover ./...

# 特定パッケージ
go test -v ./internal/service/
```

### 3. ビルド

```bash
# 開発用ビルド
go build -o todo-api ./cmd/api/

# 本番用ビルド（最適化）
go build -ldflags="-s -w" -o todo-api ./cmd/api/

# クロスコンパイル（Linux向け）
GOOS=linux GOARCH=amd64 go build -o todo-api-linux ./cmd/api/
```

### 4. 実行

```bash
# ローカル実行
./todo-api

# または直接実行
go run ./cmd/api/
```

## コーディング規約

### 命名規則

- **パッケージ名**: 小文字、単数形 (`handler`, `service`, `repository`)
- **構造体**: PascalCase (`TodoHandler`, `TodoService`)
- **インターフェース**: PascalCase, 動詞＋er (`TodoRepository`)
- **メソッド**: PascalCase (`GetTodoByID`, `CreateTodo`)
- **変数**: camelCase (`todoHandler`, `dbPath`)
- **定数**: PascalCase または UPPER_SNAKE_CASE

### コメント規約

```go
// Package handler provides HTTP handlers for the TODO API.
//
// This package implements RESTful API endpoints following best practices.
package handler

// TodoHandler handles HTTP requests for TODO resources.
//
// It depends on TodoService interface for business logic.
type TodoHandler struct {
    service service.TodoService
}

// GetAllTodos returns all TODO items.
// GET /api/todos
func (h *TodoHandler) GetAllTodos(w http.ResponseWriter, r *http.Request) {
    // implementation
}
```

### エラーハンドリング

```go
// ✅ Good: エラーをラップして情報を追加
if err != nil {
    return fmt.Errorf("TODOの取得に失敗しました: %w", err)
}

// ❌ Bad: エラー情報を失う
if err != nil {
    return fmt.Errorf("TODOの取得に失敗しました")
}
```

### テストの書き方

```go
func TestCreateTodo(t *testing.T) {
    // Setup
    repo, _ := repository.NewTodoRepository(":memory:")
    svc := service.NewTodoService(repo)

    // Test cases
    t.Run("正常系", func(t *testing.T) {
        // Arrange
        req := &model.CreateTodoRequest{
            Title: "Test",
        }

        // Act
        todo, err := svc.CreateTodo(req)

        // Assert
        if err != nil {
            t.Errorf("エラーが発生しました: %v", err)
        }
        if todo.ID == 0 {
            t.Error("IDが設定されていません")
        }
    })

    t.Run("タイトル空でエラー", func(t *testing.T) {
        // Arrange & Act & Assert
        // ...
    })
}
```

## トラブルシューティング

### よくある問題

1. **ビルドエラー: `cgo: C compiler not found`**
   ```bash
   # macOS
   xcode-select --install
   
   # Linux
   sudo apt-get install build-essential
   ```

2. **データベースロック**
   ```bash
   # データベースファイルを削除して再作成
   rm todo.db
   ./todo-api
   ```

3. **ポート8080が使用中**
   ```bash
   # プロセスを確認
   lsof -i :8080
   
   # または main.go の Addr を変更
   Addr: ":8081"
   ```

## 学習リソース

### Go言語

- [A Tour of Go](https://go.dev/tour/) - 公式チュートリアル
- [Effective Go](https://go.dev/doc/effective_go) - Goのイディオム
- [Go by Example](https://gobyexample.com/) - サンプルコード集

### アーキテクチャ

- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Dependency Injection in Go](https://blog.drewolson.org/dependency-injection-in-go)

### API設計

- [RESTful API Design](https://restfulapi.net/)
- [HTTP Status Codes](https://httpstatuses.com/)

## メンテナンス

### 依存関係の更新

```bash
# 最新の依存関係を確認
go list -u -m all

# 依存関係を更新
go get -u ./...
go mod tidy
```

### セキュリティチェック

```bash
# 脆弱性スキャン
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...
```

## プロジェクトの拡張アイデア

1. **認証・認可**
   - JWT認証の実装
   - ユーザー管理機能

2. **データベース移行**
   - PostgreSQL/MySQL対応
   - マイグレーションツール導入

3. **API機能拡張**
   - ページネーション
   - フィルタリング・検索
   - ソート機能

4. **DevOps**
   - Dockerコンテナ化
   - CI/CD パイプライン
   - Kubernetes対応

5. **監視・メトリクス**
   - Prometheus メトリクス
   - 分散トレーシング
   - ヘルスチェック拡張

---

最終更新: 2025-10-19

