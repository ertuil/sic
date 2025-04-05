package database

import (
	"log/slog"
	"os"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	slogGorm "github.com/orandin/slog-gorm"
)

type Device struct {
	gorm.Model
	DeviceName string `gorm:"device_name"`
	DeviceKey  string `gorm:"device_key"`
	Platform   string `gorm:"platform"`
	Version    string `gorm:"version"`
}

type FileHash struct {
	gorm.Model
	Filename string `gorm:"filename"`
	Hash     string `gorm:"hash"`
}

type SIVCheck struct {
	gorm.Model
	DeviceName string    `gorm:"device_name"`
	Time       time.Time `gorm:"time"`
	Status     int       `gorm:"status"`
	Message    string    `gorm:"message"`
	Filename   string    `gorm:"filename"`
	Hash       string    `gorm:"hash"`
}

var DB *gorm.DB

func DatabaseInit(database_filepath string) *gorm.DB {
	gormLogger := slogGorm.New()
	var err error
	DB, err = gorm.Open(sqlite.Open("file:"+database_filepath+"?cache=shared&mode=rwc&_pragma=journal_mode(WAL)"), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		slog.Error("Failed to connect to database", "error", err, "database_filepath", database_filepath)
		os.Exit(1)
	}
	DB.AutoMigrate(&Device{}, &FileHash{}, &SIVCheck{})
	return DB
}
