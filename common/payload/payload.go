package payload

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"

	"sic/common/cipher"
)

var (
	ErrPayloadMissing = errors.New("payload is missing")
)

type Payload struct {
	State  int    `json:"state"`
	Data   string `json:"data"`
}

func WritePayload(writer io.Writer, key []byte, src interface{}, code int) error {
	plaintext, err := json.Marshal(src)
	if err != nil {
		slog.Error("Failed to marshal payload", "error", err)
		return err
	}

	var ciphertext []byte
	if key == nil {
		ciphertext = plaintext
	} else {
		ciphertext, err = cipher.AESGCMEncrypt(key, plaintext)
		if err != nil {
			slog.Error("Failed to encrypt payload", "error", err)
			return err
		}
	}

	payload := base64.URLEncoding.EncodeToString(ciphertext)

	payload_full := Payload{
		State: code,
		Data:  payload,
	}

	payload_bytes, err := json.Marshal(payload_full)
	if err != nil {
		slog.Error("Failed to marshal payload", "error", err)
		return err
	}

	_, err = writer.Write(payload_bytes)
	if err != nil {
		slog.Error("Failed to write payload to response", "error", err)
		return err
	}

	return nil
}

func ReadPayload(reader io.ReadCloser, key []byte, dest interface{}) error {
	payload_bytes, err := io.ReadAll(reader)
	if err != nil {
		return err
	}
	defer reader.Close()

	if len(payload_bytes) == 0 {
		slog.Error("Payload is empty")
		return ErrPayloadMissing
	}

	// Decode the payload from base64
	var payload_full Payload
	err = json.Unmarshal(payload_bytes, &payload_full)
	if err != nil {
		slog.Error("Failed to unmarshal payload", "error", err)
	}

	if payload_full.State != 0 {
		slog.Error("Payload state is not 0")
		return errors.New("payload state is not 0")
	}

	payload := payload_full.Data

	if payload == "" {
		slog.Error("Payload is empty")
		return ErrPayloadMissing
	}

	ciphertext, err := base64.URLEncoding.DecodeString(payload)
	if err != nil {
		slog.Error("Failed to decode payload", "error", err)
		return err
	}

	var plaintext []byte
	if key == nil {
		plaintext = ciphertext
	} else {
		plaintext, err = cipher.AESGCMDecrypt(key, ciphertext)
		if err != nil {
			slog.Error("Failed to decrypt payload", "error", err)
			return err
		}
	}

	err = json.Unmarshal(plaintext, dest)
	if err != nil {
		slog.Error("Failed to unmarshal payload", "error", err)
		return err
	}
	return nil
}
