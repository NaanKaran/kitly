package utils

import (
	"crypto/rand"
	"math/big"
)

const (
	charset    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	codeLength = 6
)

// GenerateShortCode generates a random short code
func GenerateShortCode() (string, error) {
	code := make([]byte, codeLength)
	charsetLen := big.NewInt(int64(len(charset)))

	for i := range code {
		randomIndex, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", err
		}
		code[i] = charset[randomIndex.Int64()]
	}

	return string(code), nil
}

// IsValidCustomAlias checks if a custom alias is valid
func IsValidCustomAlias(alias string) bool {
	if len(alias) < 3 || len(alias) > 20 {
		return false
	}

	for _, char := range alias {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '-' || char == '_') {
			return false
		}
	}

	return true
}
