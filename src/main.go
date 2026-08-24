package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/ASpooky/go-reverse-proxy-kata/src/handler"
)

// reverse proxy = server side proxy
// forward proxy = client side proxy

// このサーバではリバースプロキシにてALB,cache,その他もろもろを実装する

// server instanceのdata構造
// まずは、サーバのデータ構造を考えてみたい。
// goの標準packageのnet/httpにはserverインスタンスが一般的に何を持っているべきかを示している。
// https://pkg.go.dev/net/http

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.HealthHandler)

	s := &http.Server{
		Addr:           ":8080", // port
		Handler:        mux,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1MB
	}

	// これだけでserverの完成です。
	fmt.Println("Server is started.")
	if err := s.ListenAndServe(); err != nil {
		fmt.Println("The server failed to start.")
	}
}
