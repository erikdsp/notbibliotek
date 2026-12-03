package auth

import (
	"fmt"
	"os"
	"strings"

	"github.com/alexedwards/argon2id"
)

func LoadPasswordHash(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read password hash: %w", err)
	}

	hash := strings.TrimSpace(string(data))

	if _, _, _, err := argon2id.DecodeHash(hash); err != nil {
		return "", fmt.Errorf("invalid password hash: %w", err)
	}

	return hash, nil
}

func VerifyPassword(password, hash string) (bool, error) {
	return argon2id.ComparePasswordAndHash(password, hash)
}
