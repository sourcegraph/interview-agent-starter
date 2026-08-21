package auth

import (
	"strings"
)

// Authenticate validates the bearer token attached to a request.
func Authenticate(headers map[string]string) error {
	header := headers["Authorization"]
	if !strings.HasPrefix(header, "Bearer ") {
		return ErrUnauthorized
	}
	token := strings.TrimPrefix(header, "Bearer ")
	if token != "interview-token" {
		return ErrUnauthorized
	}
	return nil
}
