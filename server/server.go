package server

import (
	"encoding/csv"
	"io"
	"log/slog"
	"os"
	"sic/common/logger"
	"sic/server/api"
	"sic/server/config"
	"sic/server/database"
	"sic/server/period"
	"strings"
)

func InsertHash (config_file string, hash_file string, debug bool) {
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

	file, err := os.Open(hash_file)
	if err != nil {
		slog.Error("Failed to open hash file", "error", err, "hash_file", hash_file)
		os.Exit(1)
	}
	defer file.Close()

	content := csv.NewReader(file)
	for {
		record, err := content.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			slog.Error("Failed to read hash file", "error", err, "hash_file", hash_file)
			os.Exit(1)
		}

		database.DB.Model(&database.FileHash{}).Create(&database.FileHash{
			Filename: record[0],
			Hash:     strings.TrimSpace(record[1]),
		})
		database.DB.Commit()
	}
}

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

	go period.ServeTimer()
	api.Serve()
}