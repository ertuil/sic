package client

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sic/common/cipher"
	"sic/common/hash"
	"sic/common/logger"
	"sic/common/payload"
	"time"
)


const (
	PERIOD = 15 * time.Minute
)

var (
	ServerAddress string
)

func Serve(server string, device string, debug bool) {

	logger.LoggerInit(debug)

	ServerAddress = server
	if ServerAddress == "" {
		slog.Error("Server address is empty")
		os.Exit(1)
	}

	body := bytes.NewBuffer(nil)
	err := payload.WritePayload(body, cipher.INIT_KEY, payload.RegisterRequest{
		DeviceName: device,
	})
	if err != nil {
		slog.Error("Failed to write payload", "error", err)
		return
	}
	resp, err := http.Post(ServerAddress + "/register", "application/json", body)
	if err != nil {
		slog.Error("Failed to send request", "error", err)
		return
	}

	if resp.StatusCode != http.StatusOK {
		slog.Error("Failed to register device", "status_code", resp.StatusCode)
		return
	}
	var register_response payload.RegisterResponse
	err = payload.ReadPayload(resp.Body, cipher.INIT_KEY, &register_response)
	if err != nil {
		slog.Error("Failed to read response", "error", err)
		return
	}
	slog.Info("Device registered", "device_key", register_response.DeviceKey)


	key, err := hex.DecodeString(register_response.DeviceKey)
	if err != nil {
		slog.Error("Failed to decode device key", "error", err)
		return
	}
	fmt.Printf("Key: %x\n", key)

	pt := []byte("Hello, World!")
	ct, err := cipher.AESGCMEncrypt(key, pt)
	if err != nil {
		fmt.Println("Error encrypting:", err)
		return
	}
	fmt.Printf("Ciphertext: %x\n", ct)
	pt2, err := cipher.AESGCMDecrypt(key, ct)
	if err != nil {
		fmt.Println("Error decrypting:", err)
		return
	}
	fmt.Printf("Plaintext: %s\n", pt2)

	ret, err := hash.HashFile("/bin/bash")
	if err != nil {
		fmt.Println("Error hashing file:", err)
		return
	}
	fmt.Printf("Hash: %s\n", ret)

}