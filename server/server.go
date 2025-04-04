package server

import (
	"os"
	"sic/common/logger"
	"sic/server/database"
	"log/slog"
)

func Serve() {
	logger.LoggerInit()
	database_file := "db.sqlite3"
	database.DatabaseInit(database_file)
	if database.DB == nil {
		slog.Error("Failed to initialize database", "database_file", database_file)
		os.Exit(1)
	}
}