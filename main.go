package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// --- Метрики Prometheus ---
var (
	requestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "pulse_requests_total",
		Help: "Всего запросов",
	}, []string{"path", "status"})

	requestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "pulse_request_duration_seconds",
		Help:    "Время обработки запроса",
		Buckets: prometheus.DefBuckets,
	}, []string{"path"})
)

// --- JSON-логирование (как в BSS-платформе) ---
func logJSON(level, msg, path string, status int, dur time.Duration) {
	entry := map[string]interface{}{
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
		"level":       level,
		"message":     msg,
		"path":        path,
		"status":      status,
		"duration_ms": dur.Milliseconds(),
	}
	b, _ := json.Marshal(entry)
	log.Println(string(b))
}

// --- Хендлеры ---
func healthHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok","service":"pulse-api"}`))
	dur := time.Since(start)
	requestsTotal.WithLabelValues("/health", "200").Inc()
	requestDuration.WithLabelValues("/health").Observe(dur.Seconds())
	logJSON("INFO", "health check ok", "/health", 200, dur)
}

func readyHandler(w http.ResponseWriter, r *http.Request) {
	// Readiness probe — проверяет готовность принимать трафик
	// В реальном сервисе тут проверяли бы БД, кэш и т.д.
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"ready":true}`))
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/ready", readyHandler)
	http.Handle("/metrics", promhttp.Handler()) // Prometheus scrape endpoint

	logJSON("INFO", "server starting", "/", 0, 0)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
