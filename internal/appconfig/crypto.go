package appconfig

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	keyLength = 32
	ivLength  = 16
)

type configKeys struct {
	encryption     []byte
	tunnelInstance []byte
}

func deriveKeys(master []byte) (configKeys, error) {
	encryption, err := hkdf.Key(sha256.New, master, nil, "hackycy/cli/config/v1", keyLength)
	if err != nil {
		return configKeys{}, fmt.Errorf("derive configuration key: %w", err)
	}
	instance, err := hkdf.Key(sha256.New, master, nil, "hackycy/cli/tunnel-instance/v1", keyLength)
	if err != nil {
		return configKeys{}, fmt.Errorf("derive tunnel instance key: %w", err)
	}
	return configKeys{encryption: encryption, tunnelInstance: instance}, nil
}

func encryptValue(plaintext string, key []byte, random io.Reader) (string, error) {
	if len(key) != keyLength {
		return "", errors.New("configuration encryption key must be 32 bytes")
	}
	iv := make([]byte, ivLength)
	if _, err := io.ReadFull(random, iv); err != nil {
		return "", fmt.Errorf("generate configuration IV: %w", err)
	}
	gcm, err := newGCM(key)
	if err != nil {
		return "", err
	}
	sealed := gcm.Seal(nil, iv, []byte(plaintext), nil)
	tagOffset := len(sealed) - gcm.Overhead()
	return strings.Join([]string{
		base64.StdEncoding.EncodeToString(iv),
		base64.StdEncoding.EncodeToString(sealed[tagOffset:]),
		base64.StdEncoding.EncodeToString(sealed[:tagOffset]),
	}, ":"), nil
}

func decryptValue(value string, key []byte) (string, error) {
	if len(key) != keyLength {
		return "", errors.New("configuration encryption key must be 32 bytes")
	}
	parts := strings.Split(value, ":")
	if len(parts) != 3 {
		return "", errors.New("invalid encrypted configuration value")
	}
	iv, err := base64.StdEncoding.DecodeString(parts[0])
	if err != nil {
		return "", fmt.Errorf("decode configuration IV: %w", err)
	}
	if len(iv) != ivLength {
		return "", errors.New("invalid encrypted configuration IV length")
	}
	tag, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return "", fmt.Errorf("decode configuration authentication tag: %w", err)
	}
	ciphertext, err := base64.StdEncoding.DecodeString(parts[2])
	if err != nil {
		return "", fmt.Errorf("decode encrypted configuration value: %w", err)
	}
	gcm, err := newGCM(key)
	if err != nil {
		return "", err
	}
	if len(tag) != gcm.Overhead() {
		return "", errors.New("invalid encrypted configuration authentication tag length")
	}
	sealed := make([]byte, 0, len(ciphertext)+len(tag))
	sealed = append(sealed, ciphertext...)
	sealed = append(sealed, tag...)
	plaintext, err := gcm.Open(nil, iv, sealed, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt configuration value: %w", err)
	}
	return string(plaintext), nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create configuration cipher: %w", err)
	}
	gcm, err := cipher.NewGCMWithNonceSize(block, ivLength)
	if err != nil {
		return nil, fmt.Errorf("create configuration GCM: %w", err)
	}
	return gcm, nil
}
