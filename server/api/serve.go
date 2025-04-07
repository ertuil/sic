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
	"sic/server/period"
	"html/template"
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
	router.HandleFunc("/submit", HandleSubmit)
	router.HandleFunc("/view", HandleView)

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
	ret := db.Find(&database.Device{}, "device_name = ?", device_name)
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
	slog.Debug("database", "db", db, "device_name", device_name)
	var device = database.Device{}
	ret := db.Find(&device, "device_name = ?", device_name)
	if ret.RowsAffected == 0 {
		slog.Error("Device not found in database (query)", "device_name", device_name)
		http.Error(w, "Device not found in database (query)", http.StatusBadRequest)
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
		Brief:      matched_group.Brief,
	}

	for _, fil := range matched_group.FIL {
		query_response.Files = append(query_response.Files, fil.Filename)
		if fil.UpdateType == "auto" {
			query_response.Sources = append(query_response.Sources, fil.PackageName)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	payload.WritePayload(w, device_key, query_response, 0)
}

func HandleSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		slog.Error("Invalid request method", "method", r.Method)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	device_name := r.Header.Get(constant.SIC_DEVICE_NAME_HEADER)

	db := database.DB
	tx := db.Begin()
	defer tx.Commit()
	var device = database.Device{}
	ret := tx.Find(&device, "device_name = ?", device_name)
	if ret.RowsAffected == 0 {
		slog.Error("Device not found in database (submit)", "device_name", device_name)
		http.Error(w, "Device not found in database (submit)", http.StatusBadRequest)
		return
	}

	if device_name == "" {
		slog.Error("Device name is empty")
		http.Error(w, "Device name is empty", http.StatusBadRequest)
		return
	}

	// Step 1: get device key
	slog.Debug("Device query request", "device_name", device_name)
	device_key, err := hex.DecodeString(device.DeviceKey)
	if err != nil {
		slog.Error("Failed to decode device key", "error", err, "device_name", device_name)
		http.Error(w, "Failed to decode device key", http.StatusInternalServerError)
		return
	}

	// Step 2: parse payload
	var submit_request payload.SubmitRequest
	err = payload.ReadPayload(r.Body, device_key, &submit_request)
	if err != nil {
		slog.Error("Failed to read submitted payload", "error", err)
		http.Error(w, "Failed to read submitted payload", http.StatusBadRequest)
		return
	}

	// Step 3: find rules
	matched_group, _ := check.GetGroupConfig(device_name)
	if matched_group.DeviceName == nil {
		slog.Error("Device not found in group config", "device_name", device_name)
		http.Error(w, "Device not found in group config", http.StatusBadRequest)
		return
	}

	// Step 4: update brief
	if matched_group.Brief {
		Brief := submit_request.Brief

		if device.Platform == "" || device.Version == "" {
			device.Platform = Brief.Platform
			device.Version = Brief.PVersion
		}
		device.CPUPercent = Brief.CPUPercent
		device.CPUTotal	= Brief.CPUTotal
		device.MemoryTotal = Brief.MemoryTotal
		device.MemoryPercent = Brief.MemoryPercent
		device.DiskTotal = Brief.DiskTotal
		device.DiskUsed = Brief.DiskUsed
		device.KernelVersion = Brief.KernelVersion
		device.KernelArch = Brief.KernelArch
		device.PFamily = Brief.PFamily
		device.Hostname = Brief.Hostname
		tx.Save(&device)
		slog.Debug("Device brief update", "device_name", device_name, "brief", Brief)
	}

	// Step 5: check hash
	receive_ts := submit_request.Timestamp
	receive_time := time.Unix(receive_ts, 0)

	err = check.FullCheck(tx, matched_group.FIL, device_name, receive_time, submit_request.HashList, submit_request.UrlList)
	if err != nil {
		slog.Error("Failed to check hash", "error", err)
		http.Error(w, "Failed to check hash", http.StatusInternalServerError)
		return
	}
	// Step 6: write response
	var submit_response payload.SubmitResponse = payload.SubmitResponse{
		Status:  0,
		Message: "OK",
	}
	w.Header().Set("Content-Type", "application/json")
	payload.WritePayload(w, device_key, submit_response, 0)
}

type ViewMessages struct {
	Messages []database.SIVCheck
}


func HandleView(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		slog.Error("Invalid request method", "method", r.Method)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	error_messages, err := period.HandleError()
	if err != nil {
		slog.Error("Failed to get error messages", "error", err)
		http.Error(w, "Failed to get error messages", http.StatusInternalServerError)
		return
	}


	tmpl, err := template.New("view").Parse(viewTemplate)
	if err != nil {
		slog.Error("Failed to parse template", "error", err)
		http.Error(w, "Failed to parse template", http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, error_messages)
	if err != nil {
		slog.Error("Failed to execute template", "error", err)
		http.Error(w, "Failed to execute template", http.StatusInternalServerError)
		return
	}
	return
}