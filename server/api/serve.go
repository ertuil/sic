package api

import (
	"encoding/hex"
	"log/slog"
	"net/http"
	"os"
	"sic/common/cipher"
	"sic/common/constant"
	"sic/common/payload"
	"sic/server/check"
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
	router.HandleFunc("/query", HandleQuery)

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
	db.Commit()
	// Process the request here
	w.Header().Set("Content-Type", "application/json")
	payload.WritePayload(w, cipher.INIT_KEY, payload.RegisterResponse{
		DeviceKey:  new_key_s,
		DeviceName: device_name,
	}, 0)
}


func HandleQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		slog.Error("Invalid request method", "method", r.Method)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	device_name := r.Header.Get(constant.SIC_DEVICE_NAME_HEADER)

	db := database.DB
	var device = database.Device{}
	ret := db.Model(&device).Find(&device, "device_name = ?", device_name)
	if ret.RowsAffected == 0 {
		slog.Error("Device not found in database", "device_name", device_name)
		http.Error(w, "Device not found in database", http.StatusBadRequest)
		return
	}
	
	slog.Debug("Device query request", "device_name", device_name)
	device_key, err := hex.DecodeString(device.DeviceKey)
	if err != nil {
		slog.Error("Failed to decode device key", "error", err, "device_name", device_name)
		http.Error(w, "Failed to decode device key", http.StatusInternalServerError)
		return
	}


	if device_name == "" {
		slog.Error("Device name is empty")
		http.Error(w, "Device name is empty", http.StatusBadRequest)
		return
	}

	matched_group, _ := check.GetGroupConfig(device_name)
	if matched_group.DeviceName == nil {
		slog.Error("Device not found in group config", "device_name", device_name)
		http.Error(w, "Device not found in group config", http.StatusBadRequest)
		return
	}

	var query_response payload.QueryResponse = payload.QueryResponse{
		DeviceName: device_name,
		Brief: matched_group.Brief,
	}

	for _, fil := range matched_group.FIL {
		query_response.Files = append(query_response.Files, fil.Filename)
	} 

	w.Header().Set("Content-Type", "application/json")
	payload.WritePayload(w, device_key, query_response, 0)
}