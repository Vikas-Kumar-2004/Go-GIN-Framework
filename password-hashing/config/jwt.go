package config

import (
	"fmt"
	"os"
)

var JWTSecret []byte

func InitJWT() error {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return fmt.Errorf("JWT_SECRET is not set")
	}

	JWTSecret = []byte(secret)
	return nil
}
