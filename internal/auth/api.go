package auth

import (
	"fmt"
	"net/http"
	"strings"
)

func GetAPIKey(headers http.Header) (string, error) {
	keyString := headers.Get("Authorization")
	if keyString == "" {
		return "", fmt.Errorf("No Authorization header")
	}
	keyParts := strings.Split(keyString, " ")
	if keyParts[0] != "ApiKey" {
		return "", fmt.Errorf("Malformed ApiKey")
	}

	return keyParts[1], nil
}
