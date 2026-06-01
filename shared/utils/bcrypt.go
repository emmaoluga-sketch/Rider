package utils

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = fmt.Errorf("invalid credentials")

// Implement password hashing using bcrypt
func HashPassword(password string) (string, error) {
	if !validatePassword(password) {
		return "", fmt.Errorf("invalid password")
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		return "", err
	}
	return string(newHash), nil
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// Implement password validation logic (e.g., minimum length, complexity)
func validatePassword(password string) bool {
	if len(password) < 8 {
		return false
	}
	return true
}

func GetEnv(key, defaultValue string) string {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
