package period

import (
	"log/slog"
	"sic/server/config"
	"sic/server/database"
	"time"
)

const (
	PERIOD = 5 * time.Minute
)

func ServeTimer() {
	slog.Info("Start timer", "period", PERIOD)
	for {
		go FireHandleTimer()
		timer := time.NewTimer(PERIOD)
		<-timer.C
	}
}

func FireHandleTimer() {
	HandleMissingDevices()
}

func HandleMissingDevices() {
	db := database.DB
	conf := config.Conf

	current_time := time.Now()
	start_time := current_time.Add(-time.Duration(conf.MISS_MIN) * time.Minute)

	exist_device_name := []string{}
	ret := db.Model(&database.Device{}).Where("device_name NOT IN (SELECT device_name FROM siv_checks WHERE time >= ?)", start_time).Select("device_name").Group("device_name").Find(&exist_device_name)

	slog.Info("Missing devices", "count", ret.RowsAffected, "devices", exist_device_name, "start_time", start_time, "current_time", current_time)

	tx := db.Begin()
	for _, device_name := range exist_device_name {
		new_check := database.SIVCheck{
			DeviceName: device_name,
			Time:       current_time,
			Status:     1,
			Filename:   "Missing",
			Message:    "Not Submitted",
		}
		tx.Save(&new_check)
		slog.Debug("Missing device check", "device_name", device_name, "time", current_time)
	}
	tx.Commit()
	slog.Info("Missing device check completed", "count", len(exist_device_name), "time", current_time)
}

func HandleError() (error_records []database.SIVCheck, err error) {
	db := database.DB
	conf := config.Conf

	current_time := time.Now()
	start_time := current_time.Add(-time.Duration(conf.ERROR_MIN) * time.Minute)

	error_records = []database.SIVCheck{}

	ret := db.Model(&database.SIVCheck{}).Where("status <> 0 AND time >= ?", start_time).Find(&error_records)

	if ret.Error != nil {
		slog.Error("Failed to retrieve error records", "error", ret.Error)
		err = ret.Error
		return
	}
	slog.Info("Find Error records", "count", ret.RowsAffected, "records", error_records, "start_time", start_time, "current_time", current_time)
	return
}
