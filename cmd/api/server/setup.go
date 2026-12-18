package server

import (
	"errors"
	"example.com/m/cmd/api/connection"
	"github.com/joho/godotenv"
	"log"
	"net/http"
	"os"
	"time"
)

var (
	ErrorNotFoundVar = errors.New("Not found enviroment variable, please setup it")
)

func SetupServer() *http.Server {
	if err := godotenv.Load(); err != nil {
		log.Fatal("cantload enviroment variable")
	}
	port, err := getEnv("HTTP_PORT", ":8080")
	if err != nil {
		return nil
	}

	return &http.Server{
		Addr:              port,
		Handler:           createHendler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
}

func createHendler() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", connection.HealthzHandler)
	mux.HandleFunc("GET /readyz", connection.ReadyzHandler)
	mux.HandleFunc("POST /api/v1/auth/register", connection.ReadyzHandler)

	return mux
}

func getEnv(key, fallback string) (string, error) {
	if value, exists := os.LookupEnv(key); exists {
		return value, nil
	}
	return fallback, ErrorNotFoundVar
}
