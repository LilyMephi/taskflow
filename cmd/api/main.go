package main

import (
	"context"
	"log"
	"net/http"
	// "os"
	"os/signal"
	"syscall"
	"time"

	"example.com/m/cmd/api/server"
)

func main() {

	srv := server.SetupServer()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Println("Слушаем :", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка: %v", err)
		}
	}()

	<-ctx.Done()

	log.Println("Останавливаем сервер...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal("Принудительная остановка:", err)
	}
	log.Println("Сервер остановлен")
}