package api

import (
	"log/slog"
	"net/http"

	"gogs-sqlite-exporter/database"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type GogsCollector struct{}

var (
	repositoriesDescriptor = prometheus.NewDesc(
		"gogs_repositories_total",
		"Total number of repositories.",
		nil, nil,
	)
	usersDescriptor = prometheus.NewDesc(
		"gogs_users_total",
		"Total number of users.",
		nil, nil,
	)
	mirrorsDescriptor = prometheus.NewDesc(
		"gogs_mirrors_total",
		"Total number of mirrored repositories.",
		nil, nil,
	)
	repositoryLastSyncDescriptor = prometheus.NewDesc(
		"gogs_repository_mirror_last_sync_timestamp_seconds",
		"Unix timestamp of the last successful mirror synchronization.",
		[]string{"repository"}, nil,
	)
	repositorySizeDescriptor = prometheus.NewDesc(
		"gogs_repository_size_bytes",
		"Size of the repository in bytes.",
		[]string{"repository"}, nil,
	)
)

func RegisterPrometheusEndpoint() {
	slog.Info("initialising Prometheus exporter")
	prometheus.MustRegister(&GogsCollector{})
	http.Handle("/metrics", promhttp.Handler())
	slog.Info("Prometheus exporter initialised")
}

func (c *GogsCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- repositoriesDescriptor
	ch <- usersDescriptor
	ch <- mirrorsDescriptor
	ch <- repositoryLastSyncDescriptor
	ch <- repositorySizeDescriptor
}

func (c *GogsCollector) Collect(ch chan<- prometheus.Metric) {
	ch <- prometheus.MustNewConstMetric(repositoriesDescriptor, prometheus.GaugeValue, database.CountRepositories())
	ch <- prometheus.MustNewConstMetric(usersDescriptor, prometheus.GaugeValue, database.CountUsers())
	ch <- prometheus.MustNewConstMetric(mirrorsDescriptor, prometheus.GaugeValue, database.CountMirrors())

	for _, repository := range database.GetRepositoryInfo() {
		ch <- prometheus.MustNewConstMetric(
			repositoryLastSyncDescriptor,
			prometheus.GaugeValue,
			float64(repository.LastSync),
			repository.Name,
		)
		ch <- prometheus.MustNewConstMetric(
			repositorySizeDescriptor,
			prometheus.GaugeValue,
			float64(repository.Size),
			repository.Name,
		)
	}
}
