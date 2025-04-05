package api

import (
	"encoding/hex"
	"log/slog"
	"net/http"
	"os"
	"sic/common/cipher"
	"sic/common/payload"
	"sic/server/config"
	"sic/server/database"
	"time"
)

func Serve() {
	address := config.Conf.Listen
	if address == "" {
		slog.Error("Listen address is empty")
		os.Exit(1)
	}

	router := http.NewServeMux()
	router.HandleFunc("/register", HandleRegister)

	srv := &http.Server{
		Addr:        address,
		Handler:     router,
		ReadTimeout: 30 * time.Second,
	}

	slog.Info("Server started", "address", address)
	err := srv.ListenAndServe()
	if err != nil {
		slog.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}

func HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		slog.Error("Invalid request method", "method", r.Method)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var register_request payload.RegisterRequest
	err := payload.ReadPayload(r.Body, cipher.INIT_KEY, &register_request)
	if err != nil {
		slog.Error("Failed to read payload", "error", err)
		http.Error(w, "Failed to read payload", http.StatusBadRequest)
		return
	}
	device_name := register_request.DeviceName

	db := database.DB
	ret := db.Model(&database.Device{}).Find(&database.Device{}, "device_name = ?", device_name)
	if ret.RowsAffected > 0 {
		slog.Error("Device already registered", "device_name", device_name)
		http.Error(w, "Device already registered", http.StatusBadRequest)
		return
	}

	new_key, err := cipher.AESNewKey()
	if err != nil {
		slog.Error("Failed to generate new key", "error", err)
		http.Error(w, "Failed to generate key", http.StatusInternalServerError)
		return
	}
	slog.Info("Generated new key", "key", hex.EncodeToString(new_key), "device_name", device_name)

	new_key_s := hex.EncodeToString(new_key)

	device := database.Device{
		DeviceName: device_name,
		DeviceKey:  new_key_s,
	}
	db.Save(&device)
	// Process the request here
	w.Header().Set("Content-Type", "application/json")
	payload.WritePayload(w, cipher.INIT_KEY, payload.RegisterResponse{
		DeviceKey:  new_key_s,
		DeviceName: device_name,
	})
}
