package security

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
)

// SecretKeySize là độ dài khóa mã hóa secret (AES-256).
const SecretKeySize = 32

func gcm(key []byte) (cipher.AEAD, error) {
	if len(key) != SecretKeySize {
		return nil, errors.New("security: encryption key must be 32 bytes")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

// Encrypt mã hóa secret cần đọc lại được; label gắn bản mã với chỗ dùng nó.
func Encrypt(key []byte, label, plain string) (string, error) {
	aead, err := gcm(key)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(aead.Seal(nil, nil, []byte(plain), []byte(label))), nil
}

// Decrypt giải mã bản do Encrypt tạo với cùng khóa và label.
func Decrypt(key []byte, label, encoded string) (string, error) {
	aead, err := gcm(key)
	if err != nil {
		return "", err
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("security: invalid encrypted value: %w", err)
	}
	plain, err := aead.Open(nil, nil, data, []byte(label))
	if err != nil {
		return "", fmt.Errorf("security: cannot decrypt value: %w", err)
	}
	return string(plain), nil
}
