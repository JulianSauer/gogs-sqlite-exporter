package main

import (
	"database/sql"
	"errors"
	"gogs-sqlite-exporter/logger"
	"log/slog"
	"net/http"
	"os"

	_ "modernc.org/sqlite"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	repos = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "gogs_repositories_total",
		Help: "Total number of repositories.",
	})
	users = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "gogs_users_total",
		Help: "Total number of users.",
	})
	mirrors = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "gogs_mirrors_total",
		Help: "Total number of mirrored repositories.",
	})
	scrapeError = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "gogs_exporter_scrape_error",
		Help: "1 if the database scrape failed, otherwise 0.",
	})
)

func count(db *sql.DB, query string) (float64, error) {
	var n float64
	err := db.QueryRow(query).Scan(&n)
	return n, err
}

func main() {

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		logger.Fatal(errors.New("DB_PATH environment variable is not set"))
	}

	db, err := sql.Open("sqlite", "file:"+dbPath+"?mode=ro")
	if err != nil {
		logger.Fatal(err)
	}
	defer db.Close()

	db.SetMaxOpenConns(1)

	for _, metric := range []prometheus.Collector{
		repos, users, mirrors, scrapeError,
	} {
		prometheus.MustRegister(metric)
	}

	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		var err error

		if reposValue, e := count(db, "SELECT COUNT(*) FROM repository"); e == nil {
			repos.Set(reposValue)
		} else {
			err = e
		}

		if usersValue, e := count(db, "SELECT COUNT(*) FROM user"); e == nil {
			users.Set(usersValue)
		} else {
			err = e
		}

		if mirrorsValue, e := count(db, "SELECT COUNT(*) FROM repository WHERE is_mirror = 1"); e == nil {
			mirrors.Set(mirrorsValue)
		} else {
			err = e
		}

		if err != nil {
			slog.Error("database scrape failed: %v", err)
			scrapeError.Set(1)
		} else {
			scrapeError.Set(0)
		}

		promhttp.Handler().ServeHTTP(w, r)
	})

	logger.Fatal(http.ListenAndServe(":8080", nil))
}
