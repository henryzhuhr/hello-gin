package main

import (
	"net/http"
	"time"

	"hello-gin/internal/routes"
)

func main() {
	// 使用统一的路由初始化
	router := routes.InitHTTPServer()

	s := &http.Server{
		Addr:           ":8080",
		Handler:        router,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	s.ListenAndServe()
}
