# gogs-sqlite-exporter
Reads from an SQLite database of [Gogs](https://gogs.io) to export metrics from it for Prometheus to scrape.

## Endpoints
```
GET /metrics
GET /health
```

## Metrics

| Metric                    | Description                           |
| ------------------------- | ------------------------------------- |
| `gogs_repositories_total` | Total number of repositories          |
| `gogs_users_total`        | Total number of users                 |
| `gogs_mirrors_total`      | Total number of mirrored repositories |

Per-repository metrics:

| Metric                                               | Description                                                  |
| ---------------------------------------------------- | ------------------------------------------------------------ |
| `gogs_repository_mirror_last_sync_timestamp_seconds` | Unix timestamp of the last successful mirror synchronization |
| `gogs_repository_size_bytes`                         | Size of the repository in bytes                              |
