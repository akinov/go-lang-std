package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/akinov/go-lang-std/internal/model"
	"github.com/akinov/go-lang-std/internal/service"
	"github.com/go-chi/chi/v5"
)

// TodoHandler はTODO関連のHTTPハンドラーをまとめた構造体です
//
// Serviceをフィールドとして持ち、HTTPリクエストを受け取って
// Serviceを呼び出し、結果をJSONレスポンスとして返します。
type TodoHandler struct {
	service service.TodoService
}

// NewTodoHandler は新しいTodoHandlerを作成します
//
// 依存性注入パターン：
// Serviceをコンストラクタで受け取ることで、実装に依存せず、
// インターフェースに依存する設計になります。
func NewTodoHandler(service service.TodoService) *TodoHandler {
	return &TodoHandler{
		service: service,
	}
}

// GetAllTodos はすべてのTODOを取得するハンドラーです
// GET /api/todos
func (h *TodoHandler) GetAllTodos(w http.ResponseWriter, r *http.Request) {
	slog.Info("GetAllTodos called")

	todos, err := h.service.GetAllTodos()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, todos)
}

// GetTodoByID は指定されたIDのTODOを取得するハンドラーです
// GET /api/todos/{id}
func (h *TodoHandler) GetTodoByID(w http.ResponseWriter, r *http.Request) {
	// URLパラメータからIDを取得
	idStr := chi.URLParam(r, "id")
	slog.Info("GetTodoByID called", "id", idStr)

	// IDを整数に変換
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "無効なIDです")
		return
	}

	todo, err := h.service.GetTodoByID(id)
	if err != nil {
		// エラーメッセージから適切なステータスコードを判断
		if contains(err.Error(), "見つかりません") || contains(err.Error(), "無効なID") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusOK, todo)
}

// CreateTodo は新しいTODOを作成するハンドラーです
// POST /api/todos
func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	slog.Info("CreateTodo called")

	// リクエストボディをデコード
	var req model.CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "リクエストボディの形式が不正です")
		return
	}
	defer r.Body.Close()

	// Serviceを呼び出してTODOを作成
	todo, err := h.service.CreateTodo(&req)
	if err != nil {
		// バリデーションエラーは400、それ以外は500
		if contains(err.Error(), "必須") || contains(err.Error(), "文字") {
			respondWithError(w, http.StatusBadRequest, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	// 201 Created で返す
	respondWithJSON(w, http.StatusCreated, todo)
}

// UpdateTodo は既存のTODOを更新するハンドラーです
// PUT /api/todos/{id}
func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	// URLパラメータからIDを取得
	idStr := chi.URLParam(r, "id")
	slog.Info("UpdateTodo called", "id", idStr)

	// IDを整数に変換
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "無効なIDです")
		return
	}

	// リクエストボディをデコード
	var req model.UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "リクエストボディの形式が不正です")
		return
	}
	defer r.Body.Close()

	// Serviceを呼び出してTODOを更新
	todo, err := h.service.UpdateTodo(id, &req)
	if err != nil {
		// エラーメッセージから適切なステータスコードを判断
		if contains(err.Error(), "見つかりません") || contains(err.Error(), "無効なID") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else if contains(err.Error(), "必須") || contains(err.Error(), "文字") || contains(err.Error(), "指定されていません") {
			respondWithError(w, http.StatusBadRequest, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusOK, todo)
}

// DeleteTodo は指定されたIDのTODOを削除するハンドラーです
// DELETE /api/todos/{id}
func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	// URLパラメータからIDを取得
	idStr := chi.URLParam(r, "id")
	slog.Info("DeleteTodo called", "id", idStr)

	// IDを整数に変換
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "無効なIDです")
		return
	}

	// Serviceを呼び出してTODOを削除
	if err := h.service.DeleteTodo(id); err != nil {
		// エラーメッセージから適切なステータスコードを判断
		if contains(err.Error(), "見つかりません") || contains(err.Error(), "無効なID") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	// 204 No Content で返す（ボディなし）
	w.WriteHeader(http.StatusNoContent)
}

// contains は文字列が部分文字列を含むかチェックするヘルパー関数です
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
