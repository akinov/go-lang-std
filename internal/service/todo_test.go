package service

import (
	"testing"

	"github.com/akinov/go-lang-std/internal/model"
	"github.com/akinov/go-lang-std/internal/repository"
)

// TestTodoService はTodoServiceの動作をテストします
func TestTodoService(t *testing.T) {
	// テスト用のインメモリリポジトリを作成
	repo, err := repository.NewTodoRepository(":memory:")
	if err != nil {
		t.Fatalf("リポジトリの作成に失敗しました: %v", err)
	}

	// サービスを作成
	service := NewTodoService(repo)

	// 1. CreateTodo のテスト
	t.Run("CreateTodo - 正常系", func(t *testing.T) {
		req := &model.CreateTodoRequest{
			Title:       "テストTODO",
			Description: "これはテストです",
		}

		todo, err := service.CreateTodo(req)
		if err != nil {
			t.Errorf("CreateTodo が失敗しました: %v", err)
		}

		if todo.ID == 0 {
			t.Error("IDが設定されていません")
		}
		if todo.Title != "テストTODO" {
			t.Errorf("期待されるタイトル: 'テストTODO', 実際: '%s'", todo.Title)
		}
		if todo.Completed {
			t.Error("新規作成時は未完了であるべきです")
		}
	})

	t.Run("CreateTodo - タイトル空でエラー", func(t *testing.T) {
		req := &model.CreateTodoRequest{
			Title:       "",
			Description: "説明のみ",
		}

		_, err := service.CreateTodo(req)
		if err == nil {
			t.Error("タイトルが空の場合はエラーになるべきです")
		}
	})

	t.Run("CreateTodo - タイトルが長すぎるとエラー", func(t *testing.T) {
		longTitle := ""
		for i := 0; i < 201; i++ {
			longTitle += "あ"
		}

		req := &model.CreateTodoRequest{
			Title: longTitle,
		}

		_, err := service.CreateTodo(req)
		if err == nil {
			t.Error("タイトルが長すぎる場合はエラーになるべきです")
		}
	})

	t.Run("CreateTodo - 空白のトリム", func(t *testing.T) {
		req := &model.CreateTodoRequest{
			Title:       "  前後に空白  ",
			Description: "  説明も空白  ",
		}

		todo, err := service.CreateTodo(req)
		if err != nil {
			t.Errorf("CreateTodo が失敗しました: %v", err)
		}

		if todo.Title != "前後に空白" {
			t.Errorf("空白がトリムされていません: '%s'", todo.Title)
		}
		if todo.Description != "説明も空白" {
			t.Errorf("空白がトリムされていません: '%s'", todo.Description)
		}
	})

	// 2. GetAllTodos のテスト
	t.Run("GetAllTodos", func(t *testing.T) {
		todos, err := service.GetAllTodos()
		if err != nil {
			t.Errorf("GetAllTodos が失敗しました: %v", err)
		}

		if len(todos) == 0 {
			t.Error("TODOが取得できませんでした")
		}
	})

	// 3. GetTodoByID のテスト
	t.Run("GetTodoByID - 正常系", func(t *testing.T) {
		todo, err := service.GetTodoByID(1)
		if err != nil {
			t.Errorf("GetTodoByID が失敗しました: %v", err)
		}

		if todo.ID != 1 {
			t.Errorf("期待されるID: 1, 実際: %d", todo.ID)
		}
	})

	t.Run("GetTodoByID - 無効なID", func(t *testing.T) {
		_, err := service.GetTodoByID(0)
		if err == nil {
			t.Error("無効なIDでエラーが返されませんでした")
		}

		_, err = service.GetTodoByID(-1)
		if err == nil {
			t.Error("負のIDでエラーが返されませんでした")
		}
	})

	t.Run("GetTodoByID - 存在しないID", func(t *testing.T) {
		_, err := service.GetTodoByID(999)
		if err == nil {
			t.Error("存在しないIDでエラーが返されませんでした")
		}
	})

	// 4. UpdateTodo のテスト
	t.Run("UpdateTodo - タイトルのみ更新", func(t *testing.T) {
		newTitle := "更新されたタイトル"
		req := &model.UpdateTodoRequest{
			Title: &newTitle,
		}

		todo, err := service.UpdateTodo(1, req)
		if err != nil {
			t.Errorf("UpdateTodo が失敗しました: %v", err)
		}

		if todo.Title != newTitle {
			t.Errorf("タイトルが更新されていません")
		}
	})

	t.Run("UpdateTodo - 完了状態の更新", func(t *testing.T) {
		completed := true
		req := &model.UpdateTodoRequest{
			Completed: &completed,
		}

		todo, err := service.UpdateTodo(1, req)
		if err != nil {
			t.Errorf("UpdateTodo が失敗しました: %v", err)
		}

		if !todo.Completed {
			t.Errorf("完了状態が更新されていません")
		}
	})

	t.Run("UpdateTodo - 全フィールド更新", func(t *testing.T) {
		newTitle := "完全に更新"
		newDesc := "新しい説明"
		completed := false
		req := &model.UpdateTodoRequest{
			Title:       &newTitle,
			Description: &newDesc,
			Completed:   &completed,
		}

		todo, err := service.UpdateTodo(1, req)
		if err != nil {
			t.Errorf("UpdateTodo が失敗しました: %v", err)
		}

		if todo.Title != newTitle || todo.Description != newDesc || todo.Completed != completed {
			t.Error("フィールドが正しく更新されていません")
		}
	})

	t.Run("UpdateTodo - フィールド未指定でエラー", func(t *testing.T) {
		req := &model.UpdateTodoRequest{}

		_, err := service.UpdateTodo(1, req)
		if err == nil {
			t.Error("更新フィールドが指定されていない場合はエラーになるべきです")
		}
	})

	t.Run("UpdateTodo - 無効なタイトル", func(t *testing.T) {
		emptyTitle := ""
		req := &model.UpdateTodoRequest{
			Title: &emptyTitle,
		}

		_, err := service.UpdateTodo(1, req)
		if err == nil {
			t.Error("空のタイトルでエラーが返されませんでした")
		}
	})

	// 5. DeleteTodo のテスト
	t.Run("DeleteTodo - 正常系", func(t *testing.T) {
		// まず新しいTODOを作成
		req := &model.CreateTodoRequest{
			Title: "削除テスト",
		}
		created, err := service.CreateTodo(req)
		if err != nil {
			t.Fatalf("テストデータの作成に失敗しました: %v", err)
		}

		// 削除
		err = service.DeleteTodo(created.ID)
		if err != nil {
			t.Errorf("DeleteTodo が失敗しました: %v", err)
		}

		// 削除確認
		_, err = service.GetTodoByID(created.ID)
		if err == nil {
			t.Error("削除されたTODOが取得できてしまいました")
		}
	})

	t.Run("DeleteTodo - 無効なID", func(t *testing.T) {
		err := service.DeleteTodo(0)
		if err == nil {
			t.Error("無効なIDでエラーが返されませんでした")
		}
	})

	t.Run("DeleteTodo - 存在しないID", func(t *testing.T) {
		err := service.DeleteTodo(999)
		if err == nil {
			t.Error("存在しないIDでエラーが返されませんでした")
		}
	})
}
