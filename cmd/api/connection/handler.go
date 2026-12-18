package connection

import (
	"log/slog"
	"net/http"
)

func HealthzHandler(w http.ResponseWriter, r *http.Request) {
	reqLogger := slog.Default().With(
		"method", r.Method,
		"url", r.URL.String(),
	)
	reqLogger.Info("in healthz")

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func ReadyzHandler(w http.ResponseWriter, r *http.Request) {
	reqLogger := slog.Default().With(
		"method", r.Method,
		"url", r.URL.String(),
	)
	reqLogger.Info("in readyz")

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func Handler(w http.ResponseWriter, r *http.Request) {
	reqLogger := slog.Default().With(
		"method", r.Method,
		"url", r.URL.String(),
	)
	reqLogger.Info("in readyz")

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
