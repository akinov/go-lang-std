# Go TODO API サーバー

Go言語とSQLiteで実装したシンプルなTODO管理APIサーバーです。
レイヤーアーキテクチャ（Repository/Service/Handler）を採用した、学習用のサンプルプロジェクトです。

## 特徴

- ✅ **レイヤーアーキテクチャ**: Repository/Service/Handlerの3層構造
- ✅ **依存性注入**: インターフェースによる疎結合設計
- ✅ **RESTful API**: HTTP標準に従ったAPI設計
- ✅ **SQLite**: 軽量なデータベース（ファイルベース）
- ✅ **構造化ログ**: `log/slog`による構造化ログ出力
- ✅ **グレースフルシャットダウン**: 安全なサーバー停止
- ✅ **テスト完備**: 各層のユニットテスト実装

## 技術スタック

- **Go**: 1.25.3 (1.23以降推奨)
- **データベース**: SQLite (`github.com/mattn/go-sqlite3`)
- **HTTPルーター**: Chi (`github.com/go-chi/chi/v5`)
- **CORS**: `github.com/go-chi/cors`

## プロジェクト構成

```
go-lang-std/
├── .gitignore                   # Git除外設定
├── go.mod                       # Goモジュール定義
├── go.sum                       # 依存関係のハッシュ
├── README.md                    # このファイル
├── todo.db                      # SQLiteデータベース（自動生成）
├── cmd/
│   └── api/
│       └── main.go              # エントリーポイント
└── internal/
    ├── model/
    │   └── todo.go              # データモデル
    ├── repository/
    │   ├── todo.go              # データベース層
    │   └── todo_test.go         # Repositoryテスト
    ├── service/
    │   ├── todo.go              # ビジネスロジック層
    │   └── todo_test.go         # Serviceテスト
    └── handler/
        ├── todo.go              # HTTPハンドラー層
        ├── todo_test.go         # Handlerテスト
        └── error.go             # エラーレスポンス処理
```

## セットアップ

### 1. リポジトリのクローン

```bash
git clone <repository-url>
cd go-lang-std
```

### 2. 依存関係のインストール

```bash
go mod download
```

### 3. ビルド

```bash
go build -o todo-api ./cmd/api/
```

### 4. サーバー起動

```bash
./todo-api
```

サーバーは `http://localhost:8080` で起動します。

## API仕様

### ベースURL

```
http://localhost:8080
```

### エンドポイント一覧

#### 1. ヘルスチェック

サーバーの稼働状態を確認します。

```
GET /health
```

**レスポンス例：**
```json
{
  "status": "ok"
}
```

---

#### 2. 全TODO取得

全てのTODOを取得します（作成日時の降順）。

```
GET /api/todos
```

**レスポンス例：**
```json
[
  {
    "id": 1,
    "title": "牛乳を買う",
    "description": "スーパーで低脂肪牛乳を購入",
    "completed": false,
    "created_at": "2025-10-19T14:00:00+09:00",
    "updated_at": "2025-10-19T14:00:00+09:00"
  }
]
```

---

#### 3. 特定TODO取得

IDを指定してTODOを取得します。

```
GET /api/todos/{id}
```

**パラメータ：**
- `id` (パス): TODOのID

**レスポンス例：**
```json
{
  "id": 1,
  "title": "牛乳を買う",
  "description": "スーパーで低脂肪牛乳を購入",
  "completed": false,
  "created_at": "2025-10-19T14:00:00+09:00",
  "updated_at": "2025-10-19T14:00:00+09:00"
}
```

**エラーレスポンス：**
```json
{
  "error": "Not Found",
  "message": "TODOの取得に失敗しました: ID 999 のTODOが見つかりません"
}
```

---

#### 4. TODO作成

新しいTODOを作成します。

```
POST /api/todos
Content-Type: application/json
```

**リクエストボディ：**
```json
{
  "title": "牛乳を買う",
  "description": "スーパーで低脂肪牛乳を購入"
}
```

| フィールド | 型 | 必須 | 制限 |
|-----------|-----|------|------|
| title | string | ✅ | 最大200文字 |
| description | string | ❌ | 最大1000文字 |

**レスポンス例（201 Created）：**
```json
{
  "id": 1,
  "title": "牛乳を買う",
  "description": "スーパーで低脂肪牛乳を購入",
  "completed": false,
  "created_at": "2025-10-19T14:00:00+09:00",
  "updated_at": "2025-10-19T14:00:00+09:00"
}
```

**エラーレスポンス（400 Bad Request）：**
```json
{
  "error": "Bad Request",
  "message": "タイトルは必須です"
}
```

---

#### 5. TODO更新

既存のTODOを更新します（部分更新対応）。

```
PUT /api/todos/{id}
Content-Type: application/json
```

**パラメータ：**
- `id` (パス): TODOのID

**リクエストボディ：**
```json
{
  "title": "牛乳を買った",
  "completed": true
}
```

| フィールド | 型 | 必須 | 制限 |
|-----------|-----|------|------|
| title | string | ❌ | 最大200文字 |
| description | string | ❌ | 最大1000文字 |
| completed | boolean | ❌ | - |

※ 指定したフィールドのみ更新されます。

**レスポンス例（200 OK）：**
```json
{
  "id": 1,
  "title": "牛乳を買った",
  "description": "スーパーで低脂肪牛乳を購入",
  "completed": true,
  "created_at": "2025-10-19T14:00:00+09:00",
  "updated_at": "2025-10-19T14:05:00+09:00"
}
```

---

#### 6. TODO削除

指定したIDのTODOを削除します。

```
DELETE /api/todos/{id}
```

**パラメータ：**
- `id` (パス): TODOのID

**レスポンス：**
- **204 No Content** (成功)
- **404 Not Found** (存在しないID)

---

## 使用例

### curl コマンド

```bash
# ヘルスチェック
curl http://localhost:8080/health

# 全TODO取得
curl http://localhost:8080/api/todos

# TODO作成
curl -X POST http://localhost:8080/api/todos \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Go言語の学習",
    "description": "TODO APIを実装する"
  }'

# 特定TODO取得
curl http://localhost:8080/api/todos/1

# TODO更新
curl -X PUT http://localhost:8080/api/todos/1 \
  -H "Content-Type: application/json" \
  -d '{"completed": true}'

# TODO削除
curl -X DELETE http://localhost:8080/api/todos/1
```

## テスト

### 全テスト実行

```bash
go test ./...
```

### 特定パッケージのテスト

```bash
# Repository層
go test -v ./internal/repository/

# Service層
go test -v ./internal/service/

# Handler層
go test -v ./internal/handler/
```

### カバレッジ確認

```bash
go test -cover ./...
```

## 開発

### ディレクトリ構成の説明

- **`cmd/api/`**: アプリケーションのエントリーポイント
- **`internal/`**: このプロジェクト専用のコード（外部からインポート不可）
  - **`model/`**: データモデル（構造体定義）
  - **`repository/`**: データベース層（CRUD操作）
  - **`service/`**: ビジネスロジック層（バリデーション等）
  - **`handler/`**: HTTPハンドラー層（リクエスト/レスポンス処理）

### レイヤーアーキテクチャ

```
HTTP Request
    ↓
Handler層 (HTTPリクエスト/レスポンス処理)
    ↓
Service層 (ビジネスロジック・バリデーション)
    ↓
Repository層 (データベース操作)
    ↓
Database (SQLite)
```

各層はインターフェースで抽象化されており、テスト時にモックに差し替え可能です。

## トラブルシューティング

### ポート8080が既に使用されている

別のプロセスがポートを使用している場合は、`main.go`の以下の行を変更してください：

```go
Addr: ":8080",  // → ":8081" など
```

### データベースファイルが破損した場合

`todo.db`ファイルを削除してサーバーを再起動すると、新しいデータベースが作成されます：

```bash
rm todo.db
./todo-api
```

## ライセンス

MIT License

## 学習リソース

このプロジェクトで学べること：

- Goの基本構文と標準ライブラリ
- RESTful API設計
- レイヤーアーキテクチャ
- 依存性注入パターン
- インターフェースによる抽象化
- データベース操作（`database/sql`）
- HTTPサーバーの実装
- 構造化ログ（`log/slog`）
- グレースフルシャットダウン
- ユニットテストの書き方

## 参考資料

- [Go公式ドキュメント](https://go.dev/doc/)
- [Chi Router](https://github.com/go-chi/chi)
- [SQLite](https://www.sqlite.org/)

