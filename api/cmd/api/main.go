// Command api sobe o servidor HTTP do AI Usage Tracker.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"ai-usage-tracker/internal/handler"
	"ai-usage-tracker/internal/repository"
	"ai-usage-tracker/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	port := getEnv("PORT", "8080")
	endpoint := getEnv("DYNAMODB_ENDPOINT", "http://localhost:4566")
	table := getEnv("DYNAMODB_TABLE", "usage_events")
	region := getEnv("AWS_REGION", "us-east-1")

	repo, err := repository.NewDynamoDBRepository(context.Background(), endpoint, region, table)
	if err != nil {
		slog.Error("falha ao inicializar repositório", "erro", err)
		os.Exit(1)
	}

	svc := service.NewUsageService(repo)
	h := handler.NewUsageHandler(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	app := withLogging(withCORS(mux))

	slog.Info("API iniciada", "port", port, "dynamodb_endpoint", endpoint, "tabela", table, "região", region)
	if err := http.ListenAndServe(":"+port, app); err != nil {
		slog.Error("falha ao iniciar servidor HTTP", "erro", err)
		os.Exit(1)
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"query", r.URL.RawQuery,
			"status", rec.status,
			"duration", time.Since(start).Milliseconds(),
		)
	})
}
