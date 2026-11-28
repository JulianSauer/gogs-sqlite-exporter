package main

import (
	"gogs-sqlite-exporter/api"
	"gogs-sqlite-exporter/database"
	"gogs-sqlite-exporter/logger"
	"net/http"
)

func main() {
	defer database.Close()
	api.RegisterPrometheusEndpoint()
	logger.Fatal(http.ListenAndServe(":8080", nil))
}
