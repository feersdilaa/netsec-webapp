package utils

import (
	"crypto/rand"
	"encoding/hex"
)

// GenerateRandomString creates a cryptographically secure random hex string.
// the length parameter specifies the number of random bytes; the resulting
// hex string will be twice that length.
func GenerateRandomString(length int) (string, error) {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
