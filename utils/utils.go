package utils

import (
	"crypto/rand"
	"encoding/base64"
)

func GenerateShortCode(originalURL string) string {
	b := make([]byte, 5)

	rand.Read(b)

	return base64.RawURLEncoding.EncodeToString(b)
}