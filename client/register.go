package client

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"sic/common/cipher"
	"sic/common/constant"
	"sic/common/hash"
	"sic/common/payload"
)

const (
	KEYFILE = ".sic-status"
)

type KeyState struct {
	DeviceName string `json:"device_name"`
	DeviceKey  string `json:"device_key"`
}

func InitRegister() {
	_, err := os.Stat(KEYFILE)
	if err == nil {
		err := ReadDeviceKey()
		if err != nil {
			slog.Error("Failed to read device key", "error", err)
			os.Exit(1)
		}
	} else if os.IsNotExist(err) {
		err := HandleRegister()
		if err != nil {
			slog.Error("Failed to register device", "error", err)
			os.Exit(1)
		}
	} else {
		slog.Error("Failed to get device key file", "error", err)
		os.Exit(1)
	}
}

func GetStateKey() ([]byte, error) {
	key := hash.GetSHA256([]byte(DeviceName + "state-key"))
	return hex.DecodeString(key)
}

func ReadDeviceKey() error {
	file, err := os.Open(KEYFILE)
	if err != nil {
		slog.Error("Failed to open file", "error", err)
		return err
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		slog.Error("Failed to read file", "error", err)
		return err
	}

	file_key, err := GetStateKey()
	if err != nil {
		slog.Error("Failed to get state key", "error", err)
		return err
	}
	content, err = cipher.AESGCMDecrypt(file_key, content)
	if err != nil {
		slog.Error("Failed to decrypt device key", "error", err)
		return err
	}

	ks := KeyState{}
	err = json.Unmarshal(content, &ks)
	if err != nil {
		slog.Error("Failed to unmarshal device key", "error", err)
		return err
	}
	if ks.DeviceName != DeviceName {
		slog.Error("Device name does not match", "device_name", ks.DeviceName, "expected", DeviceName)
		return errors.New("device name does not match")
	}

	device_key, err := hex.DecodeString(ks.DeviceKey)
	if err != nil {
		slog.Error("Failed to decode device key", "error", err)
		return err
	}
	slog.Info("Device key read", "device_name", ks.DeviceName)
	DeviceKey = device_key
	return nil
}

func HandleRegister() error {
	body := bytes.NewBuffer(nil)
	err := payload.WritePayload(body, cipher.INIT_KEY, payload.RegisterRequest{
		DeviceName: DeviceName,
	}, 0)
	if err != nil {
		slog.Error("Failed to write payload", "error", err)
		return err
	}

	client := &http.Client{}

	req, err := http.NewRequest("POST", ServerAddress + "/register", body)
	if err != nil {
		slog.Error("Failed to create request", "error", err)
		return err
	}
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add(constant.SIC_DEVICE_NAME_HEADER, DeviceName)

	resp, err := client.Do(req)
	if err != nil {
		slog.Error("Failed to send request", "error", err)
		return err
	}

	if resp.StatusCode != http.StatusOK {
		slog.Error("Failed to register device", "status_code", resp.StatusCode)
		return err
	}
	var register_response payload.RegisterResponse
	err = payload.ReadPayload(resp.Body, cipher.INIT_KEY, &register_response)
	if err != nil {
		slog.Error("Failed to read response", "error", err)
		return err
	}
	slog.Info("Device registered", "device_key", register_response.DeviceKey, "device_name", register_response.DeviceName)

	ks := KeyState{
		DeviceName: register_response.DeviceName,
		DeviceKey:  register_response.DeviceKey,
	}
	ks_json, err := json.Marshal(ks)
	if err != nil {
		slog.Error("Failed to marshal device key", "error", err)
		return err
	}

	file_key, err := GetStateKey()
	if err != nil {
		slog.Error("Failed to get state key", "error", err)
		return err
	}

	ciphertext, err := cipher.AESGCMEncrypt(file_key, ks_json)
	if err != nil {
		slog.Error("Failed to encrypt device key", "error", err)
		return err
	}

	err = os.WriteFile(KEYFILE, ciphertext, 0600)
	if err != nil {
		slog.Error("Failed to write device key to file", "error", err)
		return err
	}

	key_raw, err := hex.DecodeString(register_response.DeviceKey)
	if err != nil {
		slog.Error("Failed to decode device key", "error", err)
		return err
	}
	DeviceKey = key_raw
	slog.Info("Device key registered", "device_name", register_response.DeviceName)
	return nil
}