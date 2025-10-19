package repository

import (
	"testing"

	"github.com/akinov/go-lang-std/internal/model"
)

// TestTodoRepository はTodoRepositoryの基本的な動作をテストします
func TestTodoRepository(t *testing.T) {
	// インメモリデータベースを使用（テスト用）
	repo, err := NewTodoRepository(":memory:")
	if err != nil {
		t.Fatalf("リポジトリの作成に失敗しました: %v", err)
	}

	// 1. Create のテスト
	t.Run("Create", func(t *testing.T) {
		todo := &model.Todo{
			Title:       "テストTODO",
			Description: "これはテストです",
			Completed:   false,
		}

		err := repo.Create(todo)
		if err != nil {
			t.Errorf("Create が失敗しました: %v", err)
		}

		// IDが自動採番されているか確認
		if todo.ID == 0 {
			t.Error("IDが設定されていません")
		}

		// 日時が設定されているか確認
		if todo.CreatedAt.IsZero() {
			t.Error("CreatedAtが設定されていません")
		}
		if todo.UpdatedAt.IsZero() {
			t.Error("UpdatedAtが設定されていません")
		}
	})

	// 2. GetAll のテスト
	t.Run("GetAll", func(t *testing.T) {
		todos, err := repo.GetAll()
		if err != nil {
			t.Errorf("GetAll が失敗しました: %v", err)
		}

		if len(todos) == 0 {
			t.Error("TODOが取得できませんでした")
		}
	})

	// 3. GetByID のテスト
	t.Run("GetByID", func(t *testing.T) {
		// 存在するID
		todo, err := repo.GetByID(1)
		if err != nil {
			t.Errorf("GetByID が失敗しました: %v", err)
		}

		if todo.Title != "テストTODO" {
			t.Errorf("期待されるタイトル: 'テストTODO', 実際: '%s'", todo.Title)
		}

		// 存在しないID
		_, err = repo.GetByID(999)
		if err == nil {
			t.Error("存在しないIDでエラーが返されませんでした")
		}
	})

	// 4. Update のテスト
	t.Run("Update", func(t *testing.T) {
		todo := &model.Todo{
			ID:          1,
			Title:       "更新されたTODO",
			Description: "更新されました",
			Completed:   true,
		}

		err := repo.Update(todo)
		if err != nil {
			t.Errorf("Update が失敗しました: %v", err)
		}

		// 更新を確認
		updated, err := repo.GetByID(1)
		if err != nil {
			t.Errorf("更新後の取得に失敗しました: %v", err)
		}

		if updated.Title != "更新されたTODO" {
			t.Errorf("タイトルが更新されていません")
		}
		if !updated.Completed {
			t.Errorf("Completedが更新されていません")
		}
	})

	// 5. Delete のテスト
	t.Run("Delete", func(t *testing.T) {
		err := repo.Delete(1)
		if err != nil {
			t.Errorf("Delete が失敗しました: %v", err)
		}

		// 削除を確認
		_, err = repo.GetByID(1)
		if err == nil {
			t.Error("削除されたTODOが取得できてしまいました")
		}

		// 存在しないIDの削除
		err = repo.Delete(999)
		if err == nil {
			t.Error("存在しないIDの削除でエラーが返されませんでした")
		}
	})
}
