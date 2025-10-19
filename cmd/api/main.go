package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/akinov/go-lang-std/internal/handler"
	"github.com/akinov/go-lang-std/internal/repository"
	"github.com/akinov/go-lang-std/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	// ロガーの初期化（構造化ログ）
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	slog.Info("Starting TODO API Server...")

	// 依存関係の初期化（依存性注入パターン）
	// Repository → Service → Handler の順に初期化
	slog.Info("Initializing dependencies...")

	// 1. Repository層の初期化
	repo, err := repository.NewTodoRepository("./todo.db")
	if err != nil {
		slog.Error("Failed to initialize repository", "error", err)
		os.Exit(1)
	}
	slog.Info("Repository initialized", "database", "todo.db")

	// 2. Service層の初期化
	svc := service.NewTodoService(repo)
	slog.Info("Service initialized")

	// 3. Handler層の初期化
	todoHandler := handler.NewTodoHandler(svc)
	slog.Info("Handler initialized")

	// Chiルーターの作成
	r := chi.NewRouter()

	// ミドルウェアの設定
	slog.Info("Setting up middlewares...")

	// 1. リカバリーミドルウェア（パニック時に500エラーを返す）
	r.Use(middleware.Recoverer)

	// 2. リクエストIDミドルウェア（各リクエストに一意なIDを付与）
	r.Use(middleware.RequestID)

	// 3. ロガーミドルウェア（リクエスト/レスポンスをログ出力）
	r.Use(middleware.Logger)

	// 4. タイムアウトミドルウェア（60秒でタイムアウト）
	r.Use(middleware.Timeout(60 * time.Second))

	// 5. CORSミドルウェア（クロスオリジンリクエストを許可）
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"}, // 本番環境では具体的なドメインを指定すべき
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300, // 5分間キャッシュ
	}))

	// ヘルスチェックエンドポイント
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// APIルーティング（パスとメソッドの対応）
	slog.Info("Setting up routes...")
	r.Route("/api/todos", func(r chi.Router) {
		// GET /api/todos - 全TODO取得
		r.Get("/", todoHandler.GetAllTodos)

		// POST /api/todos - TODO作成
		r.Post("/", todoHandler.CreateTodo)

		// GET /api/todos/{id} - 特定TODO取得
		r.Get("/{id}", todoHandler.GetTodoByID)

		// PUT /api/todos/{id} - TODO更新
		r.Put("/{id}", todoHandler.UpdateTodo)

		// DELETE /api/todos/{id} - TODO削除
		r.Delete("/{id}", todoHandler.DeleteTodo)
	})

	// ルーティング情報をログ出力
	slog.Info("Routes registered",
		"GET", "/health",
		"GET", "/api/todos",
		"POST", "/api/todos",
		"GET", "/api/todos/{id}",
		"PUT", "/api/todos/{id}",
		"DELETE", "/api/todos/{id}",
	)

	// HTTPサーバーの設定
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// グレースフルシャットダウンの設定
	// シグナル（Ctrl+C等）を受信したら、処理中のリクエストを完了させてから終了する
	serverErrors := make(chan error, 1)

	// サーバーを別のゴルーチンで起動
	go func() {
		slog.Info("Server is starting", "address", srv.Addr)
		slog.Info("Press Ctrl+C to stop")
		serverErrors <- srv.ListenAndServe()
	}()

	// シグナルを待機するチャネル
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// ブロックして、エラーまたはシグナルを待つ
	select {
	case err := <-serverErrors:
		slog.Error("Server error", "error", err)
		os.Exit(1)

	case sig := <-shutdown:
		slog.Info("Shutdown signal received", "signal", sig)

		// シャットダウンのタイムアウト設定（最大30秒）
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// グレースフルシャットダウンを実行
		slog.Info("Shutting down server gracefully...")
		if err := srv.Shutdown(ctx); err != nil {
			slog.Error("Graceful shutdown failed", "error", err)
			// 強制終了
			if err := srv.Close(); err != nil {
				slog.Error("Failed to close server", "error", err)
			}
			os.Exit(1)
		}

		slog.Info("Server stopped successfully")
	}
}
