package users

import (
	"log"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
)

type CustomClaims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func UserTokenGenerator(username string) (string, error) {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file")
	}
	JWT_SIGNING_STRING := os.Getenv("JWT_SIGNING_STRING")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, CustomClaims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "cloud_storage",
			Subject:   "user_auth",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	})
	tokenString, err := token.SignedString([]byte(JWT_SIGNING_STRING))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
