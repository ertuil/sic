package client

import (
	"log/slog"
	"os"
	"sic/common/logger"
	"time"
)

const (
	PERIOD = 15 * time.Minute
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
}
