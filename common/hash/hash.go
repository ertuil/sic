package hash

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

func GetSHA256(content []byte) string {
    h := sha256.New()
    h.Write(content)
    bs := h.Sum(nil)

	bss := hex.EncodeToString(bs)
	return bss
}

func HashFile(filename string) (string, error) {
	f, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer f.Close()

	content, err := io.ReadAll(f)
	if err != nil {
		return "", err
	}
	hash := GetSHA256(content)
	return hash, nil
}