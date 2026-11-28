package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"gogs-sqlite-exporter/database"
)

func RegisterHealthEndpoint() {
	http.HandleFunc("/health", handleHealth)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	statusCode := http.StatusOK
	databaseStatus := "UP"
	if err := database.Check(); err != nil {
		slog.Error("health check failed", "error", err)
		statusCode = http.StatusServiceUnavailable
		databaseStatus = "DOWN"
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(struct {
		ServiceStatus  string `json:"service_status"`
		DatabaseStatus string `json:"database_status"`
	}{
		ServiceStatus:  "UP",
		DatabaseStatus: databaseStatus,
	}); err != nil {
		slog.Error("failed to write health response", "error", err)
	}
}
