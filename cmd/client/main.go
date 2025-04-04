package main

import (
	"fmt"
	"sic/common/cipher"
	"sic/common/hash"
)

func main() {
	fmt.Println("Hello, World!2")

	key, _ := cipher.AESNewKey()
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