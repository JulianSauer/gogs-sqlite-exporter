package logger

import (
	"log/slog"
	"os"
)

func Fatal(e error) {
	slog.Error("", "message", e)
	os.Exit(1)
}
