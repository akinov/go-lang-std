package service

import (
	"fmt"
	"strings"

	"github.com/akinov/go-lang-std/internal/model"
	"github.com/akinov/go-lang-std/internal/repository"
)

// TodoService はTODOのビジネスロジックを定義するインターフェースです
//
// Service層の役割：
// 1. ビジネスルールの適用（バリデーション等）
// 2. Repository層の呼び出し
// 3. エラーハンドリングとエラーメッセージの統一
type TodoService interface {
	CreateTodo(req *model.CreateTodoRequest) (*model.Todo, error)
	GetAllTodos() ([]*model.Todo, error)
	GetTodoByID(id int64) (*model.Todo, error)
	UpdateTodo(id int64, req *model.UpdateTodoRequest) (*model.Todo, error)
	DeleteTodo(id int64) error
}

// todoService はTodoServiceインターフェースの実装です
type todoService struct {
	repo repository.TodoRepository
}

// NewTodoService は新しいTodoServiceを作成します
//
// 依存性注入パターン：
// Repositoryをコンストラクタで受け取ることで、実装に依存せず、
// インターフェースに依存する設計になります。
func NewTodoService(repo repository.TodoRepository) TodoService {
	return &todoService{
		repo: repo,
	}
}

// CreateTodo は新しいTODOを作成します
func (s *todoService) CreateTodo(req *model.CreateTodoRequest) (*model.Todo, error) {
	// バリデーション
	if err := s.validateCreateRequest(req); err != nil {
		return nil, err
	}

	// リクエストからモデルを作成
	todo := &model.Todo{
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		Completed:   false, // 新規作成時は未完了
	}

	// リポジトリに保存
	if err := s.repo.Create(todo); err != nil {
		return nil, fmt.Errorf("TODOの作成に失敗しました: %w", err)
	}

	return todo, nil
}

// GetAllTodos はすべてのTODOを取得します
func (s *todoService) GetAllTodos() ([]*model.Todo, error) {
	todos, err := s.repo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("TODOの取得に失敗しました: %w", err)
	}

	// nilの場合は空のスライスを返す（JSONで[]として返すため）
	if todos == nil {
		todos = []*model.Todo{}
	}

	return todos, nil
}

// GetTodoByID は指定されたIDのTODOを取得します
func (s *todoService) GetTodoByID(id int64) (*model.Todo, error) {
	// IDのバリデーション
	if id <= 0 {
		return nil, fmt.Errorf("無効なIDです: %d", id)
	}

	todo, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("TODOの取得に失敗しました: %w", err)
	}

	return todo, nil
}

// UpdateTodo は既存のTODOを更新します
func (s *todoService) UpdateTodo(id int64, req *model.UpdateTodoRequest) (*model.Todo, error) {
	// IDのバリデーション
	if id <= 0 {
		return nil, fmt.Errorf("無効なIDです: %d", id)
	}

	// 既存のTODOを取得
	todo, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("TODOの取得に失敗しました: %w", err)
	}

	// リクエストの内容で更新（指定されたフィールドのみ）
	updated := false

	if req.Title != nil {
		// タイトルのバリデーション
		title := strings.TrimSpace(*req.Title)
		if err := s.validateTitle(title); err != nil {
			return nil, err
		}
		todo.Title = title
		updated = true
	}

	if req.Description != nil {
		todo.Description = strings.TrimSpace(*req.Description)
		updated = true
	}

	if req.Completed != nil {
		todo.Completed = *req.Completed
		updated = true
	}

	// 何も更新されていない場合はエラー
	if !updated {
		return nil, fmt.Errorf("更新するフィールドが指定されていません")
	}

	// リポジトリで更新
	if err := s.repo.Update(todo); err != nil {
		return nil, fmt.Errorf("TODOの更新に失敗しました: %w", err)
	}

	return todo, nil
}

// DeleteTodo は指定されたIDのTODOを削除します
func (s *todoService) DeleteTodo(id int64) error {
	// IDのバリデーション
	if id <= 0 {
		return fmt.Errorf("無効なIDです: %d", id)
	}

	if err := s.repo.Delete(id); err != nil {
		return fmt.Errorf("TODOの削除に失敗しました: %w", err)
	}

	return nil
}

// validateCreateRequest は作成リクエストのバリデーションを行います
func (s *todoService) validateCreateRequest(req *model.CreateTodoRequest) error {
	if req == nil {
		return fmt.Errorf("リクエストが空です")
	}

	// タイトルのバリデーション
	if err := s.validateTitle(req.Title); err != nil {
		return err
	}

	// 説明の文字数チェック（任意項目）
	if len(req.Description) > 1000 {
		return fmt.Errorf("説明は1000文字以内で入力してください")
	}

	return nil
}

// validateTitle はタイトルのバリデーションを行います
func (s *todoService) validateTitle(title string) error {
	title = strings.TrimSpace(title)

	if title == "" {
		return fmt.Errorf("タイトルは必須です")
	}

	if len(title) > 200 {
		return fmt.Errorf("タイトルは200文字以内で入力してください")
	}

	return nil
}
