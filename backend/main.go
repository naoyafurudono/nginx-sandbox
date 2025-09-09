package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
)

// 全てのリクエストに対して200を返すhttpサーバ
// リクエストの内容をログに出力する

func handler(w http.ResponseWriter, r *http.Request) {
	// リクエストの内容をログに出力
	slog.Info("request", "url", r.RequestURI)

	// 200 OKレスポンスを返す
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "OK - Request received at %s\n", r.URL.Path)
}

func main() {
	h := slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{})
	l := slog.New(h)
	slog.SetDefault(l)
	// 全てのパスに対してハンドラを設定
	http.HandleFunc("/", handler)

	port := ":80"
	log.Printf("Starting server on %s", port)

	// サーバを起動
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
