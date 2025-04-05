package client

import (
	"log/slog"
	"os"
	"sic/common/logger"
	"time"
)

const (
	PERIOD = 1 * time.Minute
)

var (
	ServerAddress string
	DeviceName    string
	DeviceKey     []byte
)

func Serve(server string, device string, debug bool) {

	logger.LoggerInit(debug)

	ServerAddress = server
	if ServerAddress == "" {
		slog.Error("Server address is empty")
		os.Exit(1)
	}
	DeviceName = device

	slog.Info("Start client", "address", ServerAddress, "device", device)
	InitRegister()
	PeriodHandle()
}


func PeriodHandle() {
	for {
		go FireHandle()
		timer := time.NewTimer(PERIOD)
		<- timer.C
	}
}

func FireHandle() {
	query_response, err := HandleQuery()
	if err != nil {
		slog.Error("Failed to handle query", "error", err)
		return
	}
	slog.Debug("Query response", "response", query_response)

	err = HandleSubmit(query_response)
	if err != nil {
		slog.Error("Failed to handle submit", "error", err)
		return
	}
}