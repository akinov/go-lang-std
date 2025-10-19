package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akinov/go-lang-std/internal/model"
	"github.com/akinov/go-lang-std/internal/repository"
	"github.com/akinov/go-lang-std/internal/service"
	"github.com/go-chi/chi/v5"
)

// setupTestHandler はテスト用のハンドラーをセットアップします
func setupTestHandler(t *testing.T) *TodoHandler {
	t.Helper()

	repo, err := repository.NewTodoRepository(":memory:")
	if err != nil {
		t.Fatalf("リポジトリの作成に失敗しました: %v", err)
	}

	svc := service.NewTodoService(repo)
	return NewTodoHandler(svc)
}

// TestGetAllTodos はGetAllTodosハンドラーのテストです
func TestGetAllTodos(t *testing.T) {
	handler := setupTestHandler(t)

	// まずTODOを1つ作成
	createReq := &model.CreateTodoRequest{
		Title:       "テストTODO",
		Description: "これはテストです",
	}
	_, err := handler.service.CreateTodo(createReq)
	if err != nil {
		t.Fatalf("テストデータの作成に失敗しました: %v", err)
	}

	// リクエストを作成
	req := httptest.NewRequest(http.MethodGet, "/api/todos", nil)
	w := httptest.NewRecorder()

	// ハンドラーを実行
	handler.GetAllTodos(w, req)

	// ステータスコードを確認
	if w.Code != http.StatusOK {
		t.Errorf("期待されるステータスコード: %d, 実際: %d", http.StatusOK, w.Code)
	}

	// レスポンスボディを確認
	var todos []*model.Todo
	if err := json.NewDecoder(w.Body).Decode(&todos); err != nil {
		t.Errorf("レスポンスのデコードに失敗しました: %v", err)
	}

	if len(todos) == 0 {
		t.Error("TODOが取得できませんでした")
	}
}

// TestGetTodoByID はGetTodoByIDハンドラーのテストです
func TestGetTodoByID(t *testing.T) {
	handler := setupTestHandler(t)

	// まずTODOを1つ作成
	createReq := &model.CreateTodoRequest{
		Title: "テストTODO",
	}
	created, err := handler.service.CreateTodo(createReq)
	if err != nil {
		t.Fatalf("テストデータの作成に失敗しました: %v", err)
	}

	t.Run("正常系", func(t *testing.T) {
		// リクエストを作成
		req := httptest.NewRequest(http.MethodGet, "/api/todos/1", nil)
		w := httptest.NewRecorder()

		// chi のコンテキストを設定
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", "1")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		// ハンドラーを実行
		handler.GetTodoByID(w, req)

		// ステータスコードを確認
		if w.Code != http.StatusOK {
			t.Errorf("期待されるステータスコード: %d, 実際: %d", http.StatusOK, w.Code)
		}

		// レスポンスボディを確認
		var todo model.Todo
		if err := json.NewDecoder(w.Body).Decode(&todo); err != nil {
			t.Errorf("レスポンスのデコードに失敗しました: %v", err)
		}

		if todo.ID != created.ID {
			t.Errorf("期待されるID: %d, 実際: %d", created.ID, todo.ID)
		}
	})

	t.Run("存在しないID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/todos/999", nil)
		w := httptest.NewRecorder()

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", "999")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		handler.GetTodoByID(w, req)

		if w.Code != http.StatusNotFound {
			t.Errorf("期待されるステータスコード: %d, 実際: %d", http.StatusNotFound, w.Code)
		}
	})

	t.Run("無効なID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/todos/abc", nil)
		w := httptest.NewRecorder()

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", "abc")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		handler.GetTodoByID(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("期待されるステータスコード: %d, 実際: %d", http.StatusBadRequest, w.Code)
		}
	})
}

// TestCreateTodo はCreateTodoハンドラーのテストです
func TestCreateTodo(t *testing.T) {
	handler := setupTestHandler(t)

	t.Run("正常系", func(t *testing.T) {
		createReq := &model.CreateTodoRequest{
			Title:       "新しいTODO",
			Description: "説明",
		}

		body, _ := json.Marshal(createReq)
		req := httptest.NewRequest(http.MethodPost, "/api/todos", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.CreateTodo(w, req)

		if w.Code != http.StatusCreated {
			t.Errorf("期待されるステータスコード: %d, 実際: %d", http.StatusCreated, w.Code)
		}

		var todo model.Todo
		if err := json.NewDecoder(w.Body).Decode(&todo); err != nil {
			t.Errorf("レスポンスのデコードに失敗しました: %v", err)
		}

		if todo.Title != "新しいTODO" {
			t.Errorf("タイトルが一致しません")
		}
	})

	t.Run("タイトル空でエラー", func(t *testing.T) {
		createReq := &model.CreateTodoRequest{
			Title: "",
		}

		body, _ := json.Marshal(createReq)
		req := httptest.NewRequest(http.MethodPost, "/api/todos", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.CreateTodo(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("期待されるステータスコード: %d, 実際: %d", http.StatusBadRequest, w.Code)
		}
	})

	t.Run("不正なJSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/todos", bytes.NewReader([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.CreateTodo(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("期待されるステータスコード: %d, 実際: %d", http.StatusBadRequest, w.Code)
		}
	})
}

// TestUpdateTodo はUpdateTodoハンドラーのテストです
func TestUpdateTodo(t *testing.T) {
	handler := setupTestHandler(t)

	// テスト用のTODOを作成
	createReq := &model.CreateTodoRequest{
		Title: "元のタイトル",
	}
	_, err := handler.service.CreateTodo(createReq)
	if err != nil {
		t.Fatalf("テストデータの作成に失敗しました: %v", err)
	}

	t.Run("正常系", func(t *testing.T) {
		newTitle := "更新されたタイトル"
		completed := true
		updateReq := &model.UpdateTodoRequest{
			Title:     &newTitle,
			Completed: &completed,
		}

		body, _ := json.Marshal(updateReq)
		req := httptest.NewRequest(http.MethodPut, "/api/todos/1", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", "1")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		handler.UpdateTodo(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("期待されるステータスコード: %d, 実際: %d", http.StatusOK, w.Code)
		}

		var todo model.Todo
		if err := json.NewDecoder(w.Body).Decode(&todo); err != nil {
			t.Errorf("レスポンスのデコードに失敗しました: %v", err)
		}

		if todo.Title != newTitle {
			t.Errorf("タイトルが更新されていません")
		}
		if !todo.Completed {
			t.Errorf("完了状態が更新されていません")
		}
	})

	t.Run("存在しないID", func(t *testing.T) {
		newTitle := "更新"
		updateReq := &model.UpdateTodoRequest{
			Title: &newTitle,
		}

		body, _ := json.Marshal(updateReq)
		req := httptest.NewRequest(http.MethodPut, "/api/todos/999", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", "999")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		handler.UpdateTodo(w, req)

		if w.Code != http.StatusNotFound {
			t.Errorf("期待されるステータスコード: %d, 実際: %d", http.StatusNotFound, w.Code)
		}
	})
}

// TestDeleteTodo はDeleteTodoハンドラーのテストです
func TestDeleteTodo(t *testing.T) {
	handler := setupTestHandler(t)

	// テスト用のTODOを作成
	createReq := &model.CreateTodoRequest{
		Title: "削除されるTODO",
	}
	created, err := handler.service.CreateTodo(createReq)
	if err != nil {
		t.Fatalf("テストデータの作成に失敗しました: %v", err)
	}

	t.Run("正常系", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/todos/1", nil)
		w := httptest.NewRecorder()

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", "1")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		handler.DeleteTodo(w, req)

		if w.Code != http.StatusNoContent {
			t.Errorf("期待されるステータスコード: %d, 実際: %d", http.StatusNoContent, w.Code)
		}

		// 削除確認
		_, err := handler.service.GetTodoByID(created.ID)
		if err == nil {
			t.Error("削除されたTODOが取得できてしまいました")
		}
	})

	t.Run("存在しないID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/todos/999", nil)
		w := httptest.NewRecorder()

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", "999")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		handler.DeleteTodo(w, req)

		if w.Code != http.StatusNotFound {
			t.Errorf("期待されるステータスコード: %d, 実際: %d", http.StatusNotFound, w.Code)
		}
	})

	t.Run("無効なID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/todos/abc", nil)
		w := httptest.NewRecorder()

		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", "abc")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		handler.DeleteTodo(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("期待されるステータスコード: %d, 実際: %d", http.StatusBadRequest, w.Code)
		}
	})
}
