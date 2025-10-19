package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/akinov/go-lang-std/internal/model"
	_ "github.com/mattn/go-sqlite3" // SQLiteドライバーをインポート（blank importで副作用のみ利用）
)

// TodoRepository はTODOのデータベース操作を定義するインターフェースです
//
// インターフェースを定義することで：
// 1. テスト時にモックに差し替え可能
// 2. 将来的にデータベースを変更する際も、インターフェースを満たせば動作する
// 3. 依存性の逆転（上位層が下位層の具体実装に依存しない）
type TodoRepository interface {
	Create(todo *model.Todo) error
	GetAll() ([]*model.Todo, error)
	GetByID(id int64) (*model.Todo, error)
	Update(todo *model.Todo) error
	Delete(id int64) error
}

// sqliteTodoRepository はTodoRepositoryインターフェースのSQLite実装です
type sqliteTodoRepository struct {
	db *sql.DB
}

// NewTodoRepository は新しいTodoRepositoryを作成します
//
// dbPathパラメータにSQLiteデータベースファイルのパスを指定します。
// ":memory:" を指定するとインメモリデータベースになります（テスト用途に便利）。
func NewTodoRepository(dbPath string) (TodoRepository, error) {
	// データベースを開く
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("データベースのオープンに失敗しました: %w", err)
	}

	// 接続確認
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("データベースへの接続に失敗しました: %w", err)
	}

	repo := &sqliteTodoRepository{db: db}

	// テーブルを作成（存在しない場合のみ）
	if err := repo.migrate(); err != nil {
		return nil, fmt.Errorf("マイグレーションに失敗しました: %w", err)
	}

	return repo, nil
}

// migrate はデータベーススキーマを作成します
func (r *sqliteTodoRepository) migrate() error {
	query := `
		CREATE TABLE IF NOT EXISTS todos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			description TEXT,
			completed BOOLEAN NOT NULL DEFAULT 0,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		);
	`

	_, err := r.db.Exec(query)
	if err != nil {
		return fmt.Errorf("テーブルの作成に失敗しました: %w", err)
	}

	return nil
}

// Create は新しいTODOをデータベースに保存します
func (r *sqliteTodoRepository) Create(todo *model.Todo) error {
	query := `
		INSERT INTO todos (title, description, completed, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`

	now := time.Now()
	todo.CreatedAt = now
	todo.UpdatedAt = now

	// プリペアドステートメントを使用（SQLインジェクション対策）
	result, err := r.db.Exec(query, todo.Title, todo.Description, todo.Completed, now, now)
	if err != nil {
		return fmt.Errorf("TODOの作成に失敗しました: %w", err)
	}

	// 自動採番されたIDを取得
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("挿入されたIDの取得に失敗しました: %w", err)
	}

	todo.ID = id
	return nil
}

// GetAll はすべてのTODOを取得します
func (r *sqliteTodoRepository) GetAll() ([]*model.Todo, error) {
	query := `
		SELECT id, title, description, completed, created_at, updated_at
		FROM todos
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("TODOの取得に失敗しました: %w", err)
	}
	defer rows.Close() // 必ずクローズする（リソースリーク防止）

	var todos []*model.Todo
	for rows.Next() {
		var todo model.Todo
		err := rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Description,
			&todo.Completed,
			&todo.CreatedAt,
			&todo.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("行のスキャンに失敗しました: %w", err)
		}
		todos = append(todos, &todo)
	}

	// イテレーション中のエラーをチェック
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("行の処理中にエラーが発生しました: %w", err)
	}

	return todos, nil
}

// GetByID は指定されたIDのTODOを取得します
func (r *sqliteTodoRepository) GetByID(id int64) (*model.Todo, error) {
	query := `
		SELECT id, title, description, completed, created_at, updated_at
		FROM todos
		WHERE id = ?
	`

	var todo model.Todo
	err := r.db.QueryRow(query, id).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Description,
		&todo.Completed,
		&todo.CreatedAt,
		&todo.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		// データが見つからない場合は特別なエラーを返す
		return nil, fmt.Errorf("ID %d のTODOが見つかりません", id)
	}
	if err != nil {
		return nil, fmt.Errorf("TODOの取得に失敗しました: %w", err)
	}

	return &todo, nil
}

// Update は既存のTODOを更新します
func (r *sqliteTodoRepository) Update(todo *model.Todo) error {
	query := `
		UPDATE todos
		SET title = ?, description = ?, completed = ?, updated_at = ?
		WHERE id = ?
	`

	now := time.Now()
	todo.UpdatedAt = now

	result, err := r.db.Exec(query, todo.Title, todo.Description, todo.Completed, now, todo.ID)
	if err != nil {
		return fmt.Errorf("TODOの更新に失敗しました: %w", err)
	}

	// 更新された行数を確認
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("影響を受けた行数の取得に失敗しました: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("ID %d のTODOが見つかりません", todo.ID)
	}

	return nil
}

// Delete は指定されたIDのTODOを削除します
func (r *sqliteTodoRepository) Delete(id int64) error {
	query := `DELETE FROM todos WHERE id = ?`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("TODOの削除に失敗しました: %w", err)
	}

	// 削除された行数を確認
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("影響を受けた行数の取得に失敗しました: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("ID %d のTODOが見つかりません", id)
	}

	return nil
}
