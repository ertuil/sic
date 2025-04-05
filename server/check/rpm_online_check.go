package check

import (
	"log/slog"
	"os"
	"path/filepath"
	"sic/common/hash"

	"time"

	"github.com/sassoftware/go-rpmutils"
)


func RpmCheck(filename string, pkg_name string, pkg_url string) (h string, err error) {
	// Step 1: Download the package
	today_str := time.Now().Format("2006-01-02-150405")
	download_name := CACHE_ROOT + pkg_name + "-" +today_str + ".rpm"
	slog.Debug("Download package", "url", pkg_url, "filename", download_name)
	err = DownloadFile(pkg_url, download_name)

	if err != nil {
		slog.Error("Download file error", "filename", download_name, "error", err)
		return "", err
	}
	defer os.Remove(download_name)

	// Step 2: Extract the package
	f, err := os.Open(download_name)
	if err != nil {
		slog.Error("Open file error", "filename", download_name, "error", err)
		return "", err
	}
	defer f.Close()

	output_tar_dir := CACHE_ROOT + pkg_name + "-" +today_str+"-data"
	rpm, err := rpmutils.ReadRpm(f)
	if err != nil {
		slog.Error("Read rpm error", "filename", download_name, "error", err)
		return "", err
	}
	err = rpm.ExpandPayload(output_tar_dir)
	if err != nil {
		slog.Error("Expand rpm error", "filename", download_name, "error", err)
		return "", err
	}
	defer os.RemoveAll(output_tar_dir)
	
	final_filepath := filepath.Join(output_tar_dir, filename)
	slog.Debug("Final filepath", "filepath", final_filepath)

	h, err = hash.HashFile(final_filepath)
	if err != nil {
		slog.Error("Hash file error", "filename", final_filepath, "error", err)
		return "", err
	}
	
	slog.Debug("Online Hash result", "filename", filename, "hash", h)

	return h, nil
}