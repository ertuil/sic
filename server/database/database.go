package database

import (
	"log/slog"
	"os"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type Device struct {
	gorm.Model
	DeviceName string `gorm:"device_name"`
	DeviceKey string `gorm:"device_key"`
}


var DB *gorm.DB

func DatabaseInit(database_filepath string) (*gorm.DB) {
  var err error
  DB, err = gorm.Open(sqlite.Open(database_filepath), &gorm.Config{})
  if err != nil {
	slog.Error("Failed to connect to database", "error", err, "database_filepath", database_filepath)
	os.Exit(1)
  }
  DB.AutoMigrate(&Device{})
  return DB
}

