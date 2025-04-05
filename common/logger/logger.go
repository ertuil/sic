package logger

import (
	"log/slog"
	"os"
)

func LoggerInit(debug bool) *slog.Logger {
	option := slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	if debug {
		option.Level = slog.LevelDebug
	}
	// Create a new logger with default options
	logger := slog.New(slog.NewTextHandler(os.Stdout, &option))

	slog.SetDefault(logger)
	return logger
}