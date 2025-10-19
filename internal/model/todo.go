package model

import "time"

// Todo はTODOアイテムを表す構造体です
//
// 各フィールドには JSONタグが付いており、JSON形式への変換時に使用されます。
// `json:"id"` のように指定すると、JSONのキー名を制御できます。
// `omitempty` を付けると、値がゼロ値の場合にJSONから省略されます。
type Todo struct {
	// ID はTODOの一意な識別子（データベースで自動採番）
	ID int64 `json:"id"`

	// Title はTODOのタイトル（必須項目）
	Title string `json:"title"`

	// Description はTODOの詳細説明（任意項目）
	Description string `json:"description,omitempty"`

	// Completed はTODOの完了状態
	// true: 完了、false: 未完了
	Completed bool `json:"completed"`

	// CreatedAt はTODOが作成された日時
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt はTODOが最後に更新された日時
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateTodoRequest はTODO作成時のリクエストボディを表す構造体です
//
// クライアントからのリクエストで必要な情報のみを受け取ります。
// IDや日時フィールドはサーバー側で自動生成されるため含まれません。
type CreateTodoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

// UpdateTodoRequest はTODO更新時のリクエストボディを表す構造体です
//
// 更新可能な全てのフィールドを含みます。
// ポインタ型を使用することで、フィールドが指定されていない（nil）か、
// 空文字列/falseが明示的に指定されたかを区別できます。
type UpdateTodoRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Completed   *bool   `json:"completed,omitempty"`
}
