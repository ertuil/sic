package client

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sic/common/constant"
	"sic/common/hash"
	"sic/common/payload"
	"time"
)

func HandleSubmit(query_resonse payload.QueryResponse) (error) {

	submit_request := payload.SubmitRequest{
		Timestamp:  time.Now().Unix(),
		DeviceName: DeviceName,
		HashList: make(map[string]string),
	}

	if query_resonse.Brief {
		submit_request.Brief = GetStats()
	}

	for _, filename := range query_resonse.Files {
		hash, err := hash.HashFile(filename)
		if err != nil {
			slog.Warn("Hash file error", "filename", filename, "error", err)
			submit_request.HashList[filename] = ""
		}
		submit_request.HashList[filename] = hash
	}
	slog.Debug("Submit hashes", "info", submit_request)

	body := bytes.NewBuffer(nil)
	err := payload.WritePayload(body, DeviceKey, submit_request, 0)
	if err != nil {
		slog.Error("Failed to write submit payload", "error", err)
		return err
	}

	client := &http.Client{}

	req, err := http.NewRequest("POST", ServerAddress + "/submit", body)
	if err != nil {
		slog.Error("Failed to create submit request", "error", err)
		return err
	}
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add(constant.SIC_DEVICE_NAME_HEADER, DeviceName)

	resp, err := client.Do(req)

	if err != nil {
		slog.Error("Failed to send submit form", "error", err)
		return err
	}

	if resp.StatusCode != http.StatusOK {
		slog.Error("Failed to submit hash information", "status_code", resp.StatusCode)
		return errors.New("failed to submit information code:" + fmt.Sprint(resp.StatusCode))
	}

	submit_respose := payload.SubmitResponse{}
	err = payload.ReadPayload(resp.Body, DeviceKey, &submit_respose)
	if err != nil {
		slog.Error("Failed to read submit response", "error", err)
		return err
	}

	if submit_respose.Status != 0 {
		slog.Error("Failed to submit hash information", "status_code", submit_respose.Status, "message", submit_respose.Message)
		return errors.New("failed to submit information code:" + fmt.Sprint(submit_respose.Status) + " message:" + submit_respose.Message)
	}

	return nil
}