package check

import (
	"archive/tar"
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sic/common/hash"
	"time"

	"log/slog"

	"github.com/xi2/xz"
)

const (
	CACHE_ROOT = "cache/"
)


func DownloadFile(pkg_url string, download_name string) (error) {
    // Get the data

	err := exec.Command("wget", pkg_url, "-O", download_name).Run()
    if err != nil {
        return err
    }
	return nil
}

func Decompress(filePath string, destDir string) error {
	f, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	// Create an xz Reader to read the compressed data
	xr, err := xz.NewReader(bytes.NewReader(f), 0)
	if err != nil {
		return err
	}

	// Open and iterate through the files in the archive.
	tr := tar.NewReader(xr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}

		if err != nil {
			return err
		}

		destFilePath := filepath.Join(destDir, hdr.Name)
		destFileParentDir := filepath.Dir(destFilePath)

		// Create the parent directory path if it does not exist
		err = os.MkdirAll(destFileParentDir, 0755)
		if err != nil {
			return err
		}

		if hdr.Typeflag == tar.TypeDir {
			continue
		}

		if hdr.Typeflag == tar.TypeReg {
			destFile, err := os.Create(destFilePath)
			if err != nil {
				return err
			}

			defer destFile.Close()

			if _, err := io.Copy(destFile, tr); err != nil {
				return err
			}
		}
	}

	return nil
}


func DebCheck(filename string, pkg_name string, pkg_url string) (h string, err error) {
	// Step 1: Download the package
	today_str := time.Now().Format("2006-01-02-150405")
	download_name := CACHE_ROOT + pkg_name + "-" +today_str + ".deb"
	slog.Debug("Download package", "url", pkg_url, "filename", download_name)
	err = DownloadFile(pkg_url, download_name)

	if err != nil {
		slog.Error("Download file error", "filename", download_name, "error", err)
		return "", err
	}
	// defer os.Remove(download_name)


	// Step 2: Unpack the package
	output_tar_dir := CACHE_ROOT + pkg_name + "-" +today_str
	os.Mkdir(output_tar_dir, 0755)
	var x []byte
	if runtime.GOOS == "darwin" {
		ret := exec.Command("ar", "-xvf", download_name, "-C" ,output_tar_dir)
		x, err = ret.Output()
	} else {
		ret := exec.Command("ar", "xv", download_name, "--output="+output_tar_dir)
		x, err = ret.Output()
	}

	slog.Debug("Tar command output", "output", string(x))
	if err != nil {
		slog.Error("Tar command error", "filename", download_name, "error", err)
		return "", err
	}
	slog.Debug("Tar command output", "output", string(x))
	// defer os.RemoveAll(output_tar_dir)

	// Step 3: unpack the data.tar.xz
	data_xz := filepath.Join(output_tar_dir, "data.tar.xz")
	dest_root := CACHE_ROOT + pkg_name + "-" +today_str + "-data/"
	slog.Debug("Unpack data.tar.xz", "filename", data_xz, "dest", dest_root)
	err = Decompress(data_xz, dest_root)
	if err != nil {
		return "", err
	}
	// defer os.RemoveAll(dest_root)

	// Step 4: hash the file
	final_filepath := filepath.Join(dest_root, filename)
	slog.Debug("Final filepath", "filepath", final_filepath)

	h, err = hash.HashFile(final_filepath)
	if err != nil {
		slog.Error("Hash file error", "filename", final_filepath, "error", err)
		return "", err
	}
	
	slog.Debug("Online Hash result", "filename", filename, "hash", h)

	return h, nil
}