package logger

import (
	"log/slog"
	"os"
)

func LoggerInit() *slog.Logger {
	// Create a new logger with default options
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	slog.SetDefault(logger)
	return logger
}