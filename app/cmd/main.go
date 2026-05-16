package main

import (
	"context"
	"fmt"
	"hw1/infra/app"
	"hw1/infra/cache"
	"hw1/infra/config"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {
	// Режим healthcheck: /server healthcheck
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		port := os.Getenv("HTTP_PORT")
		if port == "" {
			port = "8080"
		}
		resp, err := http.Get("http://127.0.0.1:" + port + "/health")
		if err != nil || resp.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		resp.Body.Close()
		os.Exit(0)
	}

	fmt.Println("Starting app...")

	// Контекст с отменой по сигналам OS (Ctrl+C, SIGTERM)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Загрузить .env файл (опционально)
	if err := godotenv.Load(); err != nil {
		fmt.Println("No .env file found, using environment variables")
	}

	cnf, err := config.InitConfig()
	if err != nil {
		panic(err)
	}

	// инициализируем redis
	cacheClient, err := cache.InitCache(ctx, cnf.Redis)
	if err != nil {
		panic(err)
	}
	defer cacheClient.Close()

	// запускаем приложение
	application := app.NewApp(cnf)
	if err := application.Run(ctx, cacheClient); err != nil {
		panic(err)
	}

	fmt.Println("Server stopped gracefully")
}
