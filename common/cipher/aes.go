package cipher

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"io"
	"time"
)

var (
	KEY = []byte("0123456789abcdef") // 16 bytes key for AES-128
	AD  = "sic-ad"                   // Additional data
)

func AESNewKey() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	return key, nil
}

// AESGCMEncrypt encrypts the plaintext using AES-GCM with the given key.
func AESGCMEncrypt(key []byte, plaintext []byte) ([]byte, error) {

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	tag_s := "sic" + time.Now().Format("2006-01-02")

	aesgcm, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}

	ciphertext := aesgcm.Seal(nil, nil, plaintext, []byte(tag_s))
	return ciphertext, nil
}

// AESGCMDecrypt decrypts the ciphertext using AES-GCM with the given key.
func AESGCMDecrypt(key []byte, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	tag_s := "sic" + time.Now().Format("2006-01-02")

	aesgcm, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}

	plaintext, err := aesgcm.Open(nil, nil, ciphertext, []byte(tag_s))
	if err != nil {
		return nil, err
	}
	return plaintext, nil
}
