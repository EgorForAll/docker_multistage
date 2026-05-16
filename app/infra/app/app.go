package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"hw1/infra/cache"
	"hw1/infra/config"
	"hw1/infra/handlers"
)

type App struct {
	config *config.Config
}

func NewApp(cnf *config.Config) *App {
	return &App{
		config: cnf,
	}
}

func (a *App) Run(ctx context.Context, cache *cache.Cache) error {
	h := handlers.NewHandlers(cache)

	mux := http.NewServeMux()
	mux.HandleFunc("/increment", h.Inc)
	mux.HandleFunc("/health", h.Health)

	addr := ":" + a.config.Http.Port
	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	// Запускаем сервер в горутине
	go func() {
		fmt.Printf("HTTP server listening on %s\n", addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("HTTP server error: %v\n", err)
		}
	}()

	// Ждём сигнала завершения из контекста
	<-ctx.Done()
	fmt.Println("Shutting down server...")

	// Даём серверу время на завершение активных соединений
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return server.Shutdown(shutdownCtx)
}
