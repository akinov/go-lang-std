package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// ErrorResponse はエラーレスポンスの構造体です
//
// APIのエラーレスポンスを統一したフォーマットで返すために使用します。
type ErrorResponse struct {
	Error   string `json:"error"`             // エラーメッセージ
	Message string `json:"message,omitempty"` // 詳細メッセージ（任意）
}

// respondWithError はエラーレスポンスをJSON形式でクライアントに返します
//
// HTTPステータスコードとエラーメッセージを指定して、
// 統一されたエラーレスポンスを生成します。
func respondWithError(w http.ResponseWriter, code int, message string) {
	// エラーログを出力
	slog.Error("API error", "status", code, "message", message)

	respondWithJSON(w, code, ErrorResponse{
		Error:   http.StatusText(code),
		Message: message,
	})
}

// respondWithJSON はデータをJSON形式でクライアントに返します
//
// レスポンスヘッダーにContent-Typeを設定し、
// 構造体をJSONにエンコードしてレスポンスとして返します。
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	// レスポンスをJSONにエンコード
	response, err := json.Marshal(payload)
	if err != nil {
		// JSONエンコードに失敗した場合は500エラー
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Internal Server Error","message":"JSONのエンコードに失敗しました"}`))
		slog.Error("JSON encoding failed", "error", err)
		return
	}

	// Content-Typeヘッダーを設定
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	// ステータスコードを設定
	w.WriteHeader(code)
	// レスポンスボディを書き込み
	w.Write(response)
}
