package client

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os/exec"
	"sic/common/constant"
	"sic/common/hash"
	"sic/common/payload"
	"strings"
	"time"
)

func HandleSubmit(query_resonse payload.QueryResponse) (error) {

	submit_request := payload.SubmitRequest{
		Timestamp:  time.Now().Unix(),
		DeviceName: DeviceName,
		HashList: make(map[string]string),
		UrlList:  make(map[string]string),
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
	
	if query_resonse.Brief && len(query_resonse.Sources) > 0 {
		if submit_request.Brief.PFamily == "rhel" {
			for _, pkg := range query_resonse.Sources {
				var ret *exec.Cmd
				var out_str string
				if submit_request.Brief.Platform == "centos" {
					ret = exec.Command("repoquery", "-i", "--location", pkg)
					out, err := ret.Output()
					if err != nil {
						slog.Warn("Repoquery error", "package", pkg, "error", err)
						continue
					}
					out_str = string(out)
					out_str = strings.TrimSpace(out_str)
					lines := strings.Split(out_str, "\n")
					if len(lines) > 0 {
						out_str = lines[len(lines)-1]
					} else {
						slog.Warn("Repoquery output is empty", "package", pkg)
						continue
					}
					slog.Debug("Submit package url (centos)", "a", out_str)
				} else {
					ret = exec.Command("yum", "repoquery", "--location", pkg)
					out, err := ret.Output()
					if err != nil {
						slog.Warn("Yum repoquery error", "package", pkg, "error", err)
						continue
					}
					out_str = string(out)
					out_str = strings.Trim(out_str, "\n")
					slog.Debug("Submit package url (yum)", "a", out_str)
				}
				pkg_url := out_str
				submit_request.UrlList[pkg] = pkg_url
				slog.Debug("Submit package url (yum)", "package", pkg, "url", pkg_url)
			}
		} else if submit_request.Brief.PFamily == "debian" {
			for _, pkg := range query_resonse.Sources {
				ret := exec.Command("apt-get", "download", "--print-uris",pkg)
				out, err := ret.Output()
				if err != nil {
					slog.Warn("Apt-get download error", "package", pkg, "error", err)
					continue
				}
				out_str := string(out)
				out_strs := strings.Split(out_str, "'")
				if len(out_strs) <= 2 {
					continue
				}
				pkg_url := out_strs[1]
				submit_request.UrlList[pkg] = pkg_url
				slog.Debug("Submit package url (apt)", "package", pkg, "url", pkg_url)
			}
		}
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