package client

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"sic/common/constant"
	"sic/common/payload"
	"fmt"
)

func HandleQuery() (payload.QueryResponse, error) {
	query_response := payload.QueryResponse{}
	body := bytes.NewBuffer(nil)
	err := payload.WritePayload(body, DeviceKey, payload.QueryRequest{
		DeviceName: DeviceName,
	}, 0)
	if err != nil {
		slog.Error("Failed to write payload", "error", err)
		return query_response, err
	}

	client := &http.Client{}

	req, err := http.NewRequest("POST", ServerAddress + "/query", body)
	if err != nil {
		slog.Error("Failed to create request", "error", err)
		return query_response, err
	}
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add(constant.SIC_DEVICE_NAME_HEADER, DeviceName)

	resp, err := client.Do(req)

	if err != nil {
		slog.Error("Failed to send request", "error", err)
		return query_response, err
	}

	if resp.StatusCode != http.StatusOK {
		slog.Error("Failed to query device", "status_code", resp.StatusCode)
		return query_response, errors.New("failed to query device code:" + fmt.Sprint(resp.StatusCode))
	}

	err = payload.ReadPayload(resp.Body, DeviceKey, &query_response)
	if err != nil {
		slog.Error("Failed to read response", "error", err)
		return query_response, err
	}
	slog.Debug("Check Query", "device_name", query_response.DeviceName, "brief", query_response.Brief)

	return query_response, nil
}