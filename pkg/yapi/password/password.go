package password

import (
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
)

func Hash(raw, passsalt string) string {
	inner := sha1.Sum([]byte(passsalt))
	outer := sha1.Sum([]byte(raw + hex.EncodeToString(inner[:])))
	return hex.EncodeToString(outer[:])
}

func Verify(raw, passsalt, hashed string) bool {
	return Hash(raw, passsalt) == hashed
}

func NewSalt() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
