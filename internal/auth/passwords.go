package auth

import (
	"fmt"

	"github.com/alexedwards/argon2id"
)

func HashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}
	return hash, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	if password == "" {
		return false, fmt.Errorf("no password provided")
	}
	if hash == "" {
		return false, fmt.Errorf("no hash provided")
	}

	return argon2id.ComparePasswordAndHash(password, hash)
}
