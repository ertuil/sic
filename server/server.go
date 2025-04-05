package server

import (
	"log/slog"
	"os"
	"sic/common/logger"
	"sic/server/api"
	"sic/server/config"
	"sic/server/database"
)

func Serve(config_file string, debug bool) {

	logger.LoggerInit(debug)
	_, err := config.LoadConfig(config_file)
	if err != nil {
		slog.Error("Failed to load config", "error", err, "config_file", config_file)
		os.Exit(1)
	}
	if config.Conf == nil {
		slog.Error("Failed to parse config", "config_file", config_file)
		os.Exit(1)
	}
	slog.Debug("Loaded config", "config", config.Conf)

	database_file := config.Conf.Database
	if database_file == "" {
		database_file = "db.sqlite3"
	}

	database.DatabaseInit(database_file)
	if database.DB == nil {
		slog.Error("Failed to initialize database", "database_file", database_file)
		os.Exit(1)
	}

	api.Serve()
}