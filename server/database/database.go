package database

import (
	"log/slog"
	"os"
	"time"

	"github.com/glebarez/sqlite"
	slogGorm "github.com/orandin/slog-gorm"
	"gorm.io/gorm"
)

type Device struct {
	gorm.Model
	DeviceName string `gorm:"device_name"`
	DeviceKey  string `gorm:"device_key"`
	Platform   string `gorm:"platform"`
	Version    string `gorm:"version"`

	CPUTotal      int     `gorm:"cpu_total"`
	CPUPercent    float64 `gorm:"cpu_percent"`
	MemoryTotal   uint64  `gorm:"memory_total"`
	MemoryPercent float64 `gorm:"memory_used"`
	DiskTotal     uint64  `gorm:"disk_total"`
	DiskUsed      uint64  `gorm:"disk_used"`
	KernelVersion string  `gorm:"kernel_version"`
	KernelArch    string  `gorm:"kernel_arch"`
	PFamily       string  `gorm:"platform_family"`
	Hostname      string  `gorm:"hostname"`
}

type FileHash struct {
	gorm.Model
	Filename string `gorm:"filename"`
	Hash     string `gorm:"hash"`
}

type SIVCheck struct {
	gorm.Model
	DeviceName string    `gorm:"device_name"`
	Time       time.Time `gorm:"time;index"`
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
